package service

import (
	"errors"
	"testing"
	"todo-list-go/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockTaskRepository struct {
	mock.Mock
}

func (m *MockTaskRepository) FindAll() ([]domain.Task, error) {
	args := m.Called()
	return args.Get(0).([]domain.Task), args.Error(1)
}

func (m *MockTaskRepository) FindByID(id uint) (*domain.Task, error) {
	args := m.Called(id)
	return args.Get(0).(*domain.Task), args.Error(1)
}

func (m *MockTaskRepository) Create(task *domain.Task) error {
	args := m.Called(task)
	return args.Error(0)
}

func (m *MockTaskRepository) Update(task *domain.Task) error {
	args := m.Called(task)
	return args.Error(0)
}

func (m *MockTaskRepository) Delete(id uint) error {
	args := m.Called(id)
	return args.Error(0)
}

func TestTaskService_Create_Success(t *testing.T) {
	mockRepo := new(MockTaskRepository)
	service := NewTaskService(mockRepo)

	task := &domain.Task{Title: "Test Task"}
	mockRepo.On("Create", task).Return(nil)

	err := service.Create(task)

	assert.NoError(t, err)
	assert.False(t, task.Done)
	mockRepo.AssertExpectations(t)
}

func TestTaskService_Create_InvalidTitle(t *testing.T) {
	mockRepo := new(MockTaskRepository)
	service := NewTaskService(mockRepo)

	task := &domain.Task{Title: ""}

	err := service.Create(task)

	assert.Error(t, err)
	assert.Equal(t, ErrInvalidTaskTitle, err)
	mockRepo.AssertNotCalled(t, "Create", mock.Anything)
}

func TestTaskService_Update_Success(t *testing.T) {
	mockRepo := new(MockTaskRepository)
	service := NewTaskService(mockRepo)

	task := &domain.Task{ID: 1, Title: "Updated Task"}
	existingTask := &domain.Task{ID: 1, Title: "Old Task"}
	mockRepo.On("FindByID", uint(1)).Return(existingTask, nil)
	mockRepo.On("Update", task).Return(nil)

	err := service.Update(task)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestTaskService_Update_TaskNotFound(t *testing.T) {
	mockRepo := new(MockTaskRepository)
	service := NewTaskService(mockRepo)

	task := &domain.Task{ID: 999, Title: "Test"}
	mockRepo.On("FindByID", uint(999)).Return((*domain.Task)(nil), errors.New("not found"))

	err := service.Update(task)

	assert.Error(t, err)
	mockRepo.AssertNotCalled(t, "Update", mock.Anything)
}
