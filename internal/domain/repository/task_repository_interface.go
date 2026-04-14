package repository

import "todo-list-go/internal/domain"

type TaskRepository interface {
	FindAll() ([]domain.Task, error)        // [] significa que a função retorna um slice de Task, ou seja, uma lista de tarefas.
	FindByID(id uint) (*domain.Task, error) // * significa que a função retorna um ponteiro para uma Task, ou seja, a função pode retornar nil se a tarefa não for encontrada.
	Create(task *domain.Task) error         // * significa que a função recebe um ponteiro para uma Task, ou seja, a função pode modificar a tarefa passada como argumento.
	Update(task *domain.Task) error
	Delete(id uint) error
}
