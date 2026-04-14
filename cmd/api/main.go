// cmd/api/main.go ou seu arquivo principal
package main

import (
	"net/http"
	"todo-list-go/internal/domain/repository"
	"todo-list-go/internal/handler"
	"todo-list-go/internal/service"
	"todo-list-go/pkg/database"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	// 1. Inicializa o banco (seu código sqlite.go)
	db := database.NewSQLiteConnection()

	// 2. Inicializa o repositório (seu código task_gorm_repository.go)
	repo := repository.NewTaskRepository(db)

	service := service.NewTaskService(repo)

	// 3. Inicializa os handlers
	taskHandler := &handler.TaskHandler{Service: service}

	// 4. Configura o Roteador Chi
	r := chi.NewRouter()

	// Middlewares básicos do Chi
	r.Use(middleware.Logger)    // Loga as requisições no terminal
	r.Use(middleware.Recoverer) // Recupera de panics sem derrubar o server

	// Definição das rotas
	r.Route("/tasks", func(r chi.Router) {
		r.Get("/", taskHandler.GetAll)
		r.Post("/", taskHandler.Create)
		r.Get("/{id}", taskHandler.GetByID)
		r.Put("/{id}", taskHandler.Update)
		r.Delete("/{id}", taskHandler.Delete)
		// Você pode adicionar Put e Delete seguindo a mesma lógica
	})

	// 5. Inicia o servidor
	println("Servidor rodando na porta :8080")
	http.ListenAndServe(":8080", r)
}
