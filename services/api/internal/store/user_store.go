package store

import (
	"context"
	"errors"
	"strings"
	"time"

	"vikings/services/api/internal/auth"
)

var (
	ErrDuplicateEmail  = errors.New("duplicate email")
	ErrUserNotFound    = errors.New("user not found")
	ErrSessionNotFound = errors.New("session not found")
)

type UserRecord struct {
	ID        int64
	Name      string
	Email     string
	CreatedAt time.Time
}

func (u UserRecord) toAuthUser() auth.User {
	return auth.User{
		ID:        u.ID,
		Name:      u.Name,
		Email:     u.Email,
		CreatedAt: u.CreatedAt,
	}
}

func (s *Store) CreateUserForAuth(ctx context.Context, name string, email string, passwordHash string) (auth.User, error) {
	user, err := s.CreateUser(ctx, name, strings.ToLower(strings.TrimSpace(email)), passwordHash)
	if err != nil {
		if errors.Is(err, ErrDuplicateEmail) {
			return auth.User{}, auth.ErrEmailExists
		}
		return auth.User{}, err
	}

	return user.toAuthUser(), nil
}

func (s *Store) FindUserByEmailForAuth(ctx context.Context, email string) (auth.User, string, error) {
	user, passwordHash, err := s.FindUserByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return auth.User{}, "", auth.ErrInvalidCredentials
		}
		return auth.User{}, "", err
	}

	return user.toAuthUser(), passwordHash, nil
}

func (s *Store) FindUserByIDForAuth(ctx context.Context, id int64) (auth.User, error) {
	user, err := s.FindUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return auth.User{}, auth.ErrUnauthorized
		}
		return auth.User{}, err
	}

	return user.toAuthUser(), nil
}

func (s *Store) FindSessionUserIDForAuth(ctx context.Context, token string) (int64, error) {
	userID, err := s.FindSessionUserID(ctx, token)
	if err != nil {
		if errors.Is(err, ErrSessionNotFound) {
			return 0, auth.ErrUnauthorized
		}
		return 0, err
	}

	return userID, nil
}
