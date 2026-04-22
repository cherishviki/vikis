package main

import (
	"log"
	"time"

	"vikings/services/api/internal/auth"
	"vikings/services/api/internal/config"
	apihttp "vikings/services/api/internal/http"
	"vikings/services/api/internal/middleware"
	"vikings/services/api/internal/service"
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

	authService := auth.NewService(dataStore, time.Duration(cfg.AccessTTLHours)*time.Hour, time.Duration(cfg.RefreshTTLDays)*24*time.Hour)
	feedService := service.NewFeedService(dataStore)
	moderationService := service.NewModerationService(dataStore)
	quoteService := service.NewQuoteService(dataStore, moderationService, cfg.AppBaseURL)
	api := apihttp.NewAPI(dataStore, authService, feedService, quoteService, moderationService, cfg.UploadDir)
	authMiddleware := middleware.NewAuthMiddleware(dataStore)
	router := apihttp.NewRouter(api, authMiddleware, cfg.UploadDir)

	log.Printf("vikings api listening on :%s", cfg.AppPort)
	if err := router.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("run server: %v", err)
	}
}
