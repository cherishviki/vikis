package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidInput       = errors.New("invalid input")
	ErrEmailExists        = errors.New("email already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUnauthorized       = errors.New("unauthorized")
)

type User struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type UserStore interface {
	CreateUser(ctx context.Context, name string, email string, passwordHash string) (User, error)
	FindUserByEmail(ctx context.Context, email string) (User, string, error)
	FindUserByID(ctx context.Context, id int64) (User, error)
	SaveSession(ctx context.Context, token string, userID int64, ttl time.Duration) error
	FindSessionUserID(ctx context.Context, token string) (int64, error)
}

type Service struct {
	store      UserStore
	sessionTTL time.Duration
}

type AuthResult struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

func NewService(store UserStore, sessionTTL time.Duration) *Service {
	return &Service{
		store:      store,
		sessionTTL: sessionTTL,
	}
}

func (s *Service) Register(ctx context.Context, name string, email string, password string) (AuthResult, error) {
	name = strings.TrimSpace(name)
	email = normalizeEmail(email)

	if name == "" || email == "" || len(password) < 8 {
		return AuthResult{}, ErrInvalidInput
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return AuthResult{}, err
	}

	user, err := s.store.CreateUser(ctx, name, email, string(passwordHash))
	if err != nil {
		return AuthResult{}, err
	}

	token, err := generateToken()
	if err != nil {
		return AuthResult{}, err
	}

	if err := s.store.SaveSession(ctx, token, user.ID, s.sessionTTL); err != nil {
		return AuthResult{}, err
	}

	return AuthResult{
		Token: token,
		User:  user,
	}, nil
}

func (s *Service) Login(ctx context.Context, email string, password string) (AuthResult, error) {
	email = normalizeEmail(email)
	if email == "" || password == "" {
		return AuthResult{}, ErrInvalidInput
	}

	user, passwordHash, err := s.store.FindUserByEmail(ctx, email)
	if err != nil {
		return AuthResult{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)); err != nil {
		return AuthResult{}, ErrInvalidCredentials
	}

	token, err := generateToken()
	if err != nil {
		return AuthResult{}, err
	}

	if err := s.store.SaveSession(ctx, token, user.ID, s.sessionTTL); err != nil {
		return AuthResult{}, err
	}

	return AuthResult{
		Token: token,
		User:  user,
	}, nil
}

func (s *Service) Me(ctx context.Context, token string) (User, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return User{}, ErrUnauthorized
	}

	userID, err := s.store.FindSessionUserID(ctx, token)
	if err != nil {
		return User{}, err
	}

	return s.store.FindUserByID(ctx, userID)
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func generateToken() (string, error) {
	token := make([]byte, 32)
	if _, err := rand.Read(token); err != nil {
		return "", err
	}

	return hex.EncodeToString(token), nil
}
