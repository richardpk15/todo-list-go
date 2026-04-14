package repository

import (
	"todo-list-go/internal/domain"

	"gorm.io/gorm"
)

type taskGORMRepository struct {
	db *gorm.DB
}

func NewTaskRepository(db *gorm.DB) TaskRepository {
	return &taskGORMRepository{db: db}
}

func (r *taskGORMRepository) Create(task *domain.Task) error {
	return r.db.Create(task).Error
}

func (r *taskGORMRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Task{}, id).Error
}

func (r *taskGORMRepository) FindAll() ([]domain.Task, error) {
	var tasks []domain.Task
	err := r.db.Find(&tasks).Error
	return tasks, err
}

func (r *taskGORMRepository) FindByID(id uint) (*domain.Task, error) {
	var task domain.Task
	err := r.db.First(&task, id).Error
	return &task, err
}

func (r *taskGORMRepository) Update(task *domain.Task) error {
	return r.db.Save(task).Error
}
