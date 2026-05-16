package notification

import (
	"taskmanagementapi/internal/middleware"
	"taskmanagementapi/pkg/response"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(c *gin.Context) {
	items, err := h.service.List(c.Request.Context(), c.GetString(middleware.UserIDKey()))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, gin.H{"items": items})
}

func (h *Handler) MarkRead(c *gin.Context) {
	if err := h.service.MarkRead(c.Request.Context(), c.Param("notification_id"), c.GetString(middleware.UserIDKey())); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, gin.H{"status": "read"})
}

func (h *Handler) MarkAllRead(c *gin.Context) {
	if err := h.service.MarkAllRead(c.Request.Context(), c.GetString(middleware.UserIDKey())); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, gin.H{"status": "all_read"})
}
