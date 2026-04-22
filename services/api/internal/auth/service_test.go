package auth

import (
	"context"
	"errors"
	"testing"
	"time"
)

type memoryStore struct {
	usersByEmail map[string]struct {
		user         User
		passwordHash string
	}
	usersByID map[int64]User
	sessions  map[string]int64
	nextID    int64
}

func newMemoryStore() *memoryStore {
	return &memoryStore{
		usersByEmail: make(map[string]struct {
			user         User
			passwordHash string
		}),
		usersByID: make(map[int64]User),
		sessions:  make(map[string]int64),
		nextID:    1,
	}
}

func (m *memoryStore) CreateUser(_ context.Context, name string, email string, passwordHash string) (User, error) {
	if _, exists := m.usersByEmail[email]; exists {
		return User{}, ErrEmailExists
	}

	user := User{
		ID:        m.nextID,
		Name:      name,
		Email:     email,
		CreatedAt: time.Now().UTC(),
	}
	m.nextID++
	m.usersByEmail[email] = struct {
		user         User
		passwordHash string
	}{user: user, passwordHash: passwordHash}
	m.usersByID[user.ID] = user
	return user, nil
}

func (m *memoryStore) FindUserByEmail(_ context.Context, email string) (User, string, error) {
	entry, exists := m.usersByEmail[email]
	if !exists {
		return User{}, "", ErrInvalidCredentials
	}
	return entry.user, entry.passwordHash, nil
}

func (m *memoryStore) FindUserByID(_ context.Context, id int64) (User, error) {
	user, exists := m.usersByID[id]
	if !exists {
		return User{}, ErrUnauthorized
	}
	return user, nil
}

func (m *memoryStore) SaveSession(_ context.Context, token string, userID int64, _ time.Duration) error {
	m.sessions[token] = userID
	return nil
}

func (m *memoryStore) FindSessionUserID(_ context.Context, token string) (int64, error) {
	userID, exists := m.sessions[token]
	if !exists {
		return 0, ErrUnauthorized
	}
	return userID, nil
}

func TestRegisterLoginAndMe(t *testing.T) {
	service := NewService(newMemoryStore(), 24*time.Hour)
	ctx := context.Background()

	registerResult, err := service.Register(ctx, "Alice", "alice@example.com", "password123")
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}
	if registerResult.Token == "" {
		t.Fatal("register should return a token")
	}
	if registerResult.User.Email != "alice@example.com" {
		t.Fatalf("unexpected user email: %s", registerResult.User.Email)
	}

	loginResult, err := service.Login(ctx, "alice@example.com", "password123")
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}
	if loginResult.Token == "" {
		t.Fatal("login should return a token")
	}

	user, err := service.Me(ctx, loginResult.Token)
	if err != nil {
		t.Fatalf("me failed: %v", err)
	}
	if user.Name != "Alice" {
		t.Fatalf("unexpected user name: %s", user.Name)
	}
}

func TestRegisterRejectsWeakPassword(t *testing.T) {
	service := NewService(newMemoryStore(), 24*time.Hour)

	_, err := service.Register(context.Background(), "Alice", "alice@example.com", "short")
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
}
