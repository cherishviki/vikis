package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"vikings/services/api/internal/store"
)

type HealthHandler struct {
	store *store.Store
}

type dependencyStatus struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

type healthResponse struct {
	Status  string                      `json:"status"`
	Service string                      `json:"service"`
	Checks  map[string]dependencyStatus `json:"checks"`
}

func NewHealthHandler(store *store.Store) *HealthHandler {
	return &HealthHandler{store: store}
}

func (h *HealthHandler) GetHealth(c *gin.Context) {
	checks := map[string]dependencyStatus{
		"mysql": {
			OK:      true,
			Message: "connected",
		},
		"redis": {
			OK:      true,
			Message: "connected",
		},
	}

	statusCode := http.StatusOK
	statusText := "ok"

	if err := h.store.CheckMySQL(c.Request.Context()); err != nil {
		statusCode = http.StatusServiceUnavailable
		statusText = "degraded"
		checks["mysql"] = dependencyStatus{
			OK:      false,
			Message: err.Error(),
		}
	}

	if err := h.store.CheckRedis(c.Request.Context()); err != nil {
		statusCode = http.StatusServiceUnavailable
		statusText = "degraded"
		checks["redis"] = dependencyStatus{
			OK:      false,
			Message: err.Error(),
		}
	}

	c.JSON(statusCode, healthResponse{
		Status:  statusText,
		Service: "vikings-api",
		Checks:  checks,
	})
}
