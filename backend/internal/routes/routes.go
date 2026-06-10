package routes

import (
	"net/http"

	"rival-task-management-backend/internal/handlers"
	"rival-task-management-backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine) {
	api := router.Group("/api")

	api.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Task Management API is running",
		})
	})

	authRoutes := api.Group("/auth")
	{
		authRoutes.POST("/signup", handlers.Signup)
		authRoutes.POST("/login", handlers.Login)
		authRoutes.POST("/logout", handlers.Logout)
		authRoutes.GET("/me", middleware.AuthMiddleware(), handlers.Me)
	}

	taskRoutes := api.Group("/tasks")
	taskRoutes.Use(middleware.AuthMiddleware())
	{
		taskRoutes.POST("", handlers.CreateTask)
		taskRoutes.GET("", handlers.GetTasks)
		taskRoutes.GET("/:id", handlers.GetTaskByID)
		taskRoutes.PATCH("/:id", handlers.UpdateTask)
		taskRoutes.DELETE("/:id", handlers.DeleteTask)
		taskRoutes.PATCH("/:id/complete", handlers.MarkTaskComplete)
		taskRoutes.GET("/:id/activity", handlers.GetTaskActivity)
	}
}
