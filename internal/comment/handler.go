package comment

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

func (h *Handler) Create(c *gin.Context) {
	var input CreateCommentInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BindError(c, err)
		return
	}
	entity, err := h.service.Create(c.Request.Context(), c.Param("project_id"), c.Param("task_id"), c.GetString(middleware.UserIDKey()), input)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, entity)
}

func (h *Handler) List(c *gin.Context) {
	items, err := h.service.List(c.Request.Context(), c.Param("project_id"), c.Param("task_id"), c.GetString(middleware.UserIDKey()))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, gin.H{"items": items})
}

func (h *Handler) Update(c *gin.Context) {
	var input UpdateCommentInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BindError(c, err)
		return
	}
	entity, err := h.service.Update(c.Request.Context(), c.Param("project_id"), c.Param("task_id"), c.Param("comment_id"), c.GetString(middleware.UserIDKey()), input)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, entity)
}

func (h *Handler) Delete(c *gin.Context) {
	if err := h.service.Delete(c.Request.Context(), c.Param("project_id"), c.Param("task_id"), c.Param("comment_id"), c.GetString(middleware.UserIDKey())); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, gin.H{"status": "deleted"})
}
