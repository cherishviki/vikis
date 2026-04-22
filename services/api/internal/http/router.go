package http

import (
	"github.com/gin-gonic/gin"

	"vikings/services/api/internal/store"
)

func NewRouter(store *store.Store) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	handler := NewHealthHandler(store)
	router.GET("/api/health", handler.GetHealth)

	return router
}
