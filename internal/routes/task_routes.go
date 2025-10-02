package routes

import (
	"doctest/internal/config"
	"doctest/internal/delivery"
	"doctest/internal/repository"
	"doctest/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupTaskRoutes(r *gin.Engine, db *gorm.DB, cfg *config.Config) {
	// создаём зависимости
	taskRepo := repository.NewTaskRepository(db)
	taskService := service.NewTaskService(taskRepo)
	taskHandler := handler.NewTaskHandler(taskService)

	// регистрируем эндпоинты
	tasks := r.Group("/tasks")
	{
		tasks.POST("", taskHandler.CreateTask)
		tasks.GET("/users", taskHandler.GetAllUsers)
		tasks.GET("", taskHandler.GetAllTasks)
		tasks.GET("/:id", taskHandler.GetTaskByID)
		tasks.PUT("/:id", taskHandler.UpdateTask)
		tasks.DELETE("/:id", taskHandler.DeleteTask)
	}
}
