package http

import (
	"time"

	"github.com/gin-gonic/gin"

	"vikings/services/api/internal/auth"
)

func NewRouter(authStore auth.UserStore, healthStore healthStore, sessionTTLHours int) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	router.Use(corsMiddleware())

	handler := NewHealthHandler(healthStore)
	authService := auth.NewService(authStore, time.Duration(sessionTTLHours)*time.Hour)
	authHandler := NewAuthHandler(authService)

	router.GET("/api/health", handler.GetHealth)
	router.POST("/api/auth/register", authHandler.Register)
	router.POST("/api/auth/login", authHandler.Login)
	router.GET("/api/auth/me", authHandler.Me)

	return router
}
