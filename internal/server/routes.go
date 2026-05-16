package server

import (
	"time"

	"taskmanagementapi/docs"
	"taskmanagementapi/internal/auth"
	"taskmanagementapi/internal/comment"
	"taskmanagementapi/internal/middleware"
	"taskmanagementapi/internal/notification"
	"taskmanagementapi/internal/project"
	"taskmanagementapi/internal/task"
	"taskmanagementapi/internal/user"

	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func registerRoutes(router *gin.Engine, app *App, cfg interface{}) {
	_ = cfg
	docs.SwaggerInfo.BasePath = "/"

	userRepo := user.NewRepository(app.DB)
	userService := user.NewService(userRepo)
	userHandler := user.NewHandler(userService)

	authRepo := auth.NewRepository(app.DB)
	authService := auth.NewService(userRepo, authRepo, app.Tokens)
	authHandler := auth.NewHandler(authService)

	projectRepo := project.NewRepository(app.DB)
	projectService := project.NewService(projectRepo)
	projectHandler := project.NewHandler(projectService)

	notificationRepo := notification.NewRepository(app.DB)
	notificationService := notification.NewService(notificationRepo)
	notificationHandler := notification.NewHandler(notificationService)

	taskRepo := task.NewRepository(app.DB)
	taskService := task.NewService(taskRepo, projectService, app.Redis, notificationService)
	taskHandler := task.NewHandler(taskService)

	commentRepo := comment.NewRepository(app.DB)
	commentService := comment.NewService(commentRepo, projectService, taskRepo, notificationService)
	commentHandler := comment.NewHandler(commentService)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	authGroup := router.Group("/auth")
	authGroup.Use(middleware.RateLimit(app.Redis, 100, time.Second))
	{
		authGroup.POST("/register", authHandler.Register)
		authGroup.POST("/login", authHandler.Login)
		authGroup.POST("/refresh", authHandler.Refresh)
		authGroup.POST("/logout", authHandler.Logout)
	}

	protected := router.Group("/")
	protected.Use(middleware.Auth(app.Tokens))
	protected.Use(middleware.RateLimit(app.Redis, 100, time.Second))
	{
		protected.GET("/users/me", userHandler.GetMe)
		protected.PATCH("/users/me", userHandler.UpdateMe)
		protected.PATCH("/users/me/password", userHandler.ChangePassword)

		protected.POST("/projects", projectHandler.Create)
		protected.GET("/projects", projectHandler.List)
		protected.GET("/projects/:project_id", projectHandler.Get)
		protected.PATCH("/projects/:project_id", projectHandler.Update)
		protected.DELETE("/projects/:project_id", projectHandler.Delete)
		protected.POST("/projects/:project_id/members", projectHandler.AddMember)
		protected.GET("/projects/:project_id/members", projectHandler.ListMembers)
		protected.DELETE("/projects/:project_id/members/:user_id", projectHandler.RemoveMember)

		protected.POST("/projects/:project_id/tasks", taskHandler.Create)
		protected.GET("/projects/:project_id/tasks", taskHandler.List)
		protected.GET("/projects/:project_id/tasks/:task_id", taskHandler.Get)
		protected.PATCH("/projects/:project_id/tasks/:task_id", taskHandler.Update)
		protected.DELETE("/projects/:project_id/tasks/:task_id", taskHandler.Delete)

		protected.POST("/projects/:project_id/tasks/:task_id/comments", commentHandler.Create)
		protected.GET("/projects/:project_id/tasks/:task_id/comments", commentHandler.List)
		protected.PATCH("/projects/:project_id/tasks/:task_id/comments/:comment_id", commentHandler.Update)
		protected.DELETE("/projects/:project_id/tasks/:task_id/comments/:comment_id", commentHandler.Delete)

		protected.GET("/notifications", notificationHandler.List)
		protected.PATCH("/notifications/:notification_id/read", notificationHandler.MarkRead)
		protected.PATCH("/notifications/read-all", notificationHandler.MarkAllRead)
	}
}
