package service

import (
	"errors"
	"todo-list-go/internal/domain"
	"todo-list-go/internal/domain/repository"
)

var ErrInvalidTaskTitle = errors.New("invalid task title: must be between 1 and 255 characters")

type TaskService struct {
	Repo repository.TaskRepository
}

func NewTaskService(repo repository.TaskRepository) *TaskService {
	return &TaskService{Repo: repo}
}

func (s *TaskService) GetAll() ([]domain.Task, error) {
	return s.Repo.FindAll()
}

func (s *TaskService) GetByID(id uint) (*domain.Task, error) {
	return s.Repo.FindByID(id)
}

func (s *TaskService) Update(task *domain.Task) error {
	if task.Title == "" {
		return ErrInvalidTaskTitle
	}

	_, err := s.Repo.FindByID(task.ID)
	if err != nil {
		return err
	}

	return s.Repo.Update(task)
}

func (s *TaskService) Create(task *domain.Task) error {
	if task.Title == "" {
		return ErrInvalidTaskTitle
	}
	task.Done = false
	return s.Repo.Create(task)
}

func (s *TaskService) Delete(id uint) error {
	_, err := s.Repo.FindByID(id)
	if err != nil {
		return err
	}
	return s.Repo.Delete(id)
}
