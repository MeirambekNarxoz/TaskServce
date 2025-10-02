package service

import (
	"doctest/internal/dto"
	"doctest/internal/models"
	"doctest/internal/repository"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"time"
)

type TaskService struct {
	taskRepo *repository.TaskRepository
}

func NewTaskService(taskRepo *repository.TaskRepository) *TaskService {
	return &TaskService{taskRepo: taskRepo}
}

// helper для подтягивания юзера из UserService
func fetchUser(userID uint) (*dto.UserDTO, error) {
	resp, err := http.Get(fmt.Sprintf("http://user-service:8081/users/%d", userID))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		// пользователя нет, возвращаем nil без ошибки
		return nil, nil
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ошибка запроса к user-service: %s", resp.Status)
	}

	var user dto.UserDTO
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, err
	}
	return &user, nil
}

// GET all users через TaskService
func (s *TaskService) GetAllUsers() ([]*dto.UserDTO, error) {
	resp, err := http.Get("http://user-service:8081/users")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var users []*dto.UserDTO
	if err := json.NewDecoder(resp.Body).Decode(&users); err != nil {
		return nil, err
	}

	return users, nil
}

func (s *TaskService) CreateTask(req dto.CreateTaskDTO) (*dto.TaskDTO, error) {
	parsedDate, err := time.Parse("02.01.2006", req.LocalDate)
	if err != nil {
		return nil, fmt.Errorf("неправильный формат даты, нужно DD.MM.YYYY")
	}
	task := models.Task{
		Title:       req.Title,
		Description: req.Description,
		LocalDate:   parsedDate,
		Status:      models.TaskStatus(req.Status),
		UserID:      req.UserID,
	}
	// файлы уже проверены и сохранены в handler
	for _, filePath := range req.Files {
		task.Files = append(task.Files, models.File{
			FileName: filepath.Base(filePath),
			FileURL:  filePath,
			FileType: "application/octet-stream", // можно улучшить
		})
	}
	if err := s.taskRepo.CreateTask(&task); err != nil {
		return nil, err
	}
	user, err := fetchUser(task.UserID)
	if err != nil {
		return nil, err
	}

	// маппинг в DTO
	var fileDTOs []dto.FileDTO
	for _, f := range task.Files {
		fileDTOs = append(fileDTOs, dto.FileDTO{
			ID:       f.ID,
			FileName: f.FileName,
			FileURL:  f.FileURL,
			FileType: f.FileType,
		})
	}

	return &dto.TaskDTO{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		LocalDate:   task.LocalDate.Format("02.01.2006"),
		Status:      int(task.Status),
		UserID:      task.UserID,
		User:        user,
		Files:       fileDTOs,
	}, nil
}

// GET all
func (s *TaskService) GetAllTasks() ([]dto.TaskDTO, error) {
	tasks, err := s.taskRepo.GetAllTasks()
	if err != nil {
		return nil, err
	}

	var result []dto.TaskDTO
	for _, task := range tasks {
		user, err := fetchUser(task.UserID)
		if err != nil {
			return nil, err
		}

		result = append(result, dto.TaskDTO{
			ID:          task.ID,
			Title:       task.Title,
			Description: task.Description,
			LocalDate:   task.LocalDate.Format("02.01.2006"),
			Status:      int(task.Status),
			UserID:      task.UserID,
			User:        user,
		})
	}

	return result, nil
}

// GET by ID
func (s *TaskService) GetTaskByID(id uint) (*dto.TaskDTO, error) {
	task, err := s.taskRepo.GetTaskByID(id)
	if err != nil {
		return nil, err
	}

	user, err := fetchUser(task.UserID)
	if err != nil {
		return nil, err
	}

	return &dto.TaskDTO{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		LocalDate:   task.LocalDate.Format("02.01.2006"),
		Status:      int(task.Status),
		UserID:      task.UserID,
		User:        user,
	}, nil
}

// UPDATE
func (s *TaskService) UpdateTask(id uint, taskDTO dto.TaskDTO) (*dto.TaskDTO, error) {
	task, err := s.taskRepo.GetTaskByID(id)
	if err != nil {
		return nil, err
	}

	if taskDTO.Status < 0 || taskDTO.Status > 4 {
		return nil, fmt.Errorf("неправильный статус, должно быть от 0 до 4")
	}

	parsedDate, err := time.Parse("02.01.2006", taskDTO.LocalDate)
	if err != nil {
		return nil, fmt.Errorf("неправильный формат даты, нужно DD.MM.YYYY")
	}

	task.Title = taskDTO.Title
	task.Description = taskDTO.Description
	task.LocalDate = parsedDate
	task.Status = models.TaskStatus(taskDTO.Status)
	task.UserID = taskDTO.UserID

	if err := s.taskRepo.UpdateTask(task); err != nil {
		return nil, err
	}

	user, err := fetchUser(task.UserID)
	if err != nil {
		return nil, err
	}

	return &dto.TaskDTO{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		LocalDate:   task.LocalDate.Format("02.01.2006"),
		Status:      int(task.Status),
		UserID:      task.UserID,
		User:        user,
	}, nil
}

// DELETE
func (s *TaskService) DeleteTask(id uint) error {
	return s.taskRepo.DeleteTask(id)
}
