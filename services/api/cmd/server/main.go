package main

import (
	"log"

	apihttp "vikings/services/api/internal/http"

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

	router := apihttp.NewRouter(dataStore)

	log.Printf("vikings api listening on :%s", cfg.AppPort)
	if err := router.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("run server: %v", err)
	}
}
