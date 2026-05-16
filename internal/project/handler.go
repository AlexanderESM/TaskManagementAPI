package project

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
	var input CreateProjectInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BindError(c, err)
		return
	}
	project, err := h.service.Create(c.Request.Context(), c.GetString(middleware.UserIDKey()), input)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, project)
}

func (h *Handler) List(c *gin.Context) {
	projects, err := h.service.List(c.Request.Context(), c.GetString(middleware.UserIDKey()))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, gin.H{"items": projects})
}

func (h *Handler) Get(c *gin.Context) {
	project, err := h.service.Get(c.Request.Context(), c.Param("project_id"), c.GetString(middleware.UserIDKey()))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, project)
}

func (h *Handler) Update(c *gin.Context) {
	var input UpdateProjectInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BindError(c, err)
		return
	}
	project, err := h.service.Update(c.Request.Context(), c.Param("project_id"), c.GetString(middleware.UserIDKey()), input)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, project)
}

func (h *Handler) Delete(c *gin.Context) {
	if err := h.service.Delete(c.Request.Context(), c.Param("project_id"), c.GetString(middleware.UserIDKey())); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, gin.H{"status": "deleted"})
}

func (h *Handler) AddMember(c *gin.Context) {
	var input AddMemberInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BindError(c, err)
		return
	}
	if err := h.service.AddMember(c.Request.Context(), c.Param("project_id"), c.GetString(middleware.UserIDKey()), input); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, gin.H{"status": "member_added"})
}

func (h *Handler) ListMembers(c *gin.Context) {
	members, err := h.service.ListMembers(c.Request.Context(), c.Param("project_id"), c.GetString(middleware.UserIDKey()))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, gin.H{"items": members})
}

func (h *Handler) RemoveMember(c *gin.Context) {
	if err := h.service.RemoveMember(c.Request.Context(), c.Param("project_id"), c.GetString(middleware.UserIDKey()), c.Param("user_id")); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, gin.H{"status": "member_removed"})
}
