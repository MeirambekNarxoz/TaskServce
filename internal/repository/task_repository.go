package repository

import (
	"doctest/internal/models"
	"gorm.io/gorm"
)

type TaskRepository struct {
	db *gorm.DB
}

func NewTaskRepository(db *gorm.DB) *TaskRepository {
	return &TaskRepository{db}
}

// CREATE
func (r *TaskRepository) CreateTask(task *models.Task) error {
	return r.db.Create(task).Error
}

// GET all
func (r *TaskRepository) GetAllTasks() ([]models.Task, error) {
	var tasks []models.Task
	result := r.db.Find(&tasks)
	return tasks, result.Error
}

// GET by ID
func (r *TaskRepository) GetTaskByID(id uint) (*models.Task, error) {
	var task models.Task
	result := r.db.First(&task, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &task, nil
}

// UPDATE
func (r *TaskRepository) UpdateTask(task *models.Task) error {
	return r.db.Save(task).Error
}

// DELETE
func (r *TaskRepository) DeleteTask(id uint) error {
	return r.db.Delete(&models.Task{}, id).Error
}
