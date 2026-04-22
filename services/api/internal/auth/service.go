package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"vikings/services/api/internal/model"
)

var (
	ErrInvalidCredential = errors.New("invalid credential")
	ErrInvalidRefresh    = errors.New("invalid refresh token")
	ErrEmailExists       = errors.New("email already exists")
	ErrInvalidEmail      = errors.New("invalid email")
	ErrInvalidPassword   = errors.New("invalid password")
	ErrInvalidNickname   = errors.New("invalid nickname")
	ErrUnauthorized      = errors.New("unauthorized")
)

type Store interface {
	CreateUser(ctx context.Context, email string, passwordHash string, nickname string) (model.User, error)
	FindUserWithPasswordByEmail(ctx context.Context, email string) (model.User, string, error)
	FindUserByID(ctx context.Context, userID int64) (model.User, error)
	SaveAccessToken(ctx context.Context, token string, userID int64, ttl time.Duration) error
	SaveRefreshToken(ctx context.Context, token string, userID int64, ttl time.Duration) error
	FindUserIDByRefreshToken(ctx context.Context, token string) (int64, error)
}

type Service struct {
	store      Store
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewService(store Store, accessTTL time.Duration, refreshTTL time.Duration) *Service {
	return &Service{store: store, accessTTL: accessTTL, refreshTTL: refreshTTL}
}

func (s *Service) Register(ctx context.Context, email string, password string, nickname string) (*model.AuthResult, error) {
	email = normalizeEmail(email)
	nickname = strings.TrimSpace(nickname)

	if !strings.Contains(email, "@") {
		return nil, ErrInvalidEmail
	}
	if len(password) < 8 {
		return nil, ErrInvalidPassword
	}
	if len([]rune(nickname)) < 2 || len([]rune(nickname)) > 32 {
		return nil, ErrInvalidNickname
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user, err := s.store.CreateUser(ctx, email, string(passwordHash), nickname)
	if err != nil {
		if strings.Contains(err.Error(), "email already exists") {
			return nil, ErrEmailExists
		}
		return nil, err
	}

	return s.issueTokens(ctx, user)
}

func (s *Service) Login(ctx context.Context, email string, password string) (*model.AuthResult, error) {
	user, passwordHash, err := s.store.FindUserWithPasswordByEmail(ctx, normalizeEmail(email))
	if err != nil {
		return nil, ErrInvalidCredential
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)); err != nil {
		return nil, ErrInvalidCredential
	}

	return s.issueTokens(ctx, user)
}

func (s *Service) Refresh(ctx context.Context, refreshToken string) (*model.RefreshResult, error) {
	userID, err := s.store.FindUserIDByRefreshToken(ctx, strings.TrimSpace(refreshToken))
	if err != nil {
		return nil, ErrInvalidRefresh
	}

	accessToken, expireAt, err := s.issueAccessToken(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &model.RefreshResult{
		AccessToken:          accessToken,
		AccessTokenExpiresAt: expireAt,
	}, nil
}

func (s *Service) Me(ctx context.Context, userID int64) (model.User, error) {
	if userID == 0 {
		return model.User{}, ErrUnauthorized
	}
	return s.store.FindUserByID(ctx, userID)
}

func (s *Service) issueTokens(ctx context.Context, user model.User) (*model.AuthResult, error) {
	accessToken, accessExpireAt, err := s.issueAccessToken(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	refreshToken, err := randomToken()
	if err != nil {
		return nil, err
	}
	refreshExpireAt := time.Now().Add(s.refreshTTL)
	if err := s.store.SaveRefreshToken(ctx, refreshToken, user.ID, s.refreshTTL); err != nil {
		return nil, err
	}

	return &model.AuthResult{
		AccessToken:           accessToken,
		AccessTokenExpiresAt:  accessExpireAt,
		RefreshToken:          refreshToken,
		RefreshTokenExpiresAt: refreshExpireAt,
		User:                  user,
	}, nil
}

func (s *Service) issueAccessToken(ctx context.Context, userID int64) (string, time.Time, error) {
	accessToken, err := randomToken()
	if err != nil {
		return "", time.Time{}, err
	}
	expireAt := time.Now().Add(s.accessTTL)
	if err := s.store.SaveAccessToken(ctx, accessToken, userID, s.accessTTL); err != nil {
		return "", time.Time{}, err
	}
	return accessToken, expireAt, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func randomToken() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw), nil
}
