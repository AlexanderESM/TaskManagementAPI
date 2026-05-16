package task

import (
	"strconv"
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
	var input CreateTaskInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BindError(c, err)
		return
	}
	task, err := h.service.Create(c.Request.Context(), c.Param("project_id"), c.GetString(middleware.UserIDKey()), input)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, task)
}

func (h *Handler) List(c *gin.Context) {
	filter := Filter{
		Status:     c.Query("status"),
		Priority:   c.Query("priority"),
		AssigneeID: c.Query("assignee_id"),
		CreatedBy:  c.Query("created_by"),
		DueBefore:  c.Query("due_before"),
		DueAfter:   c.Query("due_after"),
		Search:     c.Query("search"),
		Page:       parseInt(c.Query("page"), 1),
		Limit:      parseInt(c.Query("limit"), 20),
		Sort:       c.Query("sort"),
	}
	items, err := h.service.List(c.Request.Context(), c.Param("project_id"), c.GetString(middleware.UserIDKey()), filter)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, gin.H{"items": items, "page": filter.Page, "limit": filter.Limit})
}

func (h *Handler) Get(c *gin.Context) {
	entity, err := h.service.Get(c.Request.Context(), c.Param("project_id"), c.Param("task_id"), c.GetString(middleware.UserIDKey()))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, entity)
}

func (h *Handler) Update(c *gin.Context) {
	var input UpdateTaskInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BindError(c, err)
		return
	}
	entity, err := h.service.Update(c.Request.Context(), c.Param("project_id"), c.Param("task_id"), c.GetString(middleware.UserIDKey()), input)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, entity)
}

func (h *Handler) Delete(c *gin.Context) {
	if err := h.service.Delete(c.Request.Context(), c.Param("project_id"), c.Param("task_id"), c.GetString(middleware.UserIDKey())); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, gin.H{"status": "deleted"})
}

func parseInt(raw string, fallback int) int {
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}
