package main

import (
	"context"
	"log"
	"time"

	apihttp "vikings/services/api/internal/http"

	"vikings/services/api/internal/auth"
	"vikings/services/api/internal/config"
	"vikings/services/api/internal/store"
)

func main() {
	cfg := config.Load()

	dataStore, err := store.New(cfg.MySQLDSN, cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		log.Fatalf("create store: %v", err)
	}
	defer func() {
		if closeErr := dataStore.Close(); closeErr != nil {
			log.Printf("close store: %v", closeErr)
		}
	}()

	router := apihttp.NewRouter(&authStoreAdapter{store: dataStore}, dataStore, cfg.SessionTTL)

	log.Printf("vikings api listening on :%s", cfg.AppPort)
	if err := router.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("run server: %v", err)
	}
}

type authStoreAdapter struct {
	store *store.Store
}

func (a *authStoreAdapter) CreateUser(ctx context.Context, name string, email string, passwordHash string) (auth.User, error) {
	return a.store.CreateUserForAuth(ctx, name, email, passwordHash)
}

func (a *authStoreAdapter) FindUserByEmail(ctx context.Context, email string) (auth.User, string, error) {
	return a.store.FindUserByEmailForAuth(ctx, email)
}

func (a *authStoreAdapter) FindUserByID(ctx context.Context, id int64) (auth.User, error) {
	return a.store.FindUserByIDForAuth(ctx, id)
}

func (a *authStoreAdapter) SaveSession(ctx context.Context, token string, userID int64, ttl time.Duration) error {
	return a.store.SaveSession(ctx, token, userID, ttl)
}

func (a *authStoreAdapter) FindSessionUserID(ctx context.Context, token string) (int64, error) {
	return a.store.FindSessionUserIDForAuth(ctx, token)
}
