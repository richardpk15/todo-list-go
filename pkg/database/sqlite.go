package database

import (
	"log"
	"todo-list-go/internal/domain"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func NewSQLiteConnection() *gorm.DB {
	db, err := gorm.Open(sqlite.Open("tasks.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect database", err)
	}

	err = db.AutoMigrate(&domain.Task{})
	// & significa que estamos passando um ponteiro para a struct Task
	// {} significa que estamos criando uma instância vazia da struct Task, apenas para que o GORM saiba qual tabela criar no banco de dados.
	if err != nil {
		log.Fatal("failed to migrate database", err)
		// Fatal é usado para registrar o erro e encerrar a aplicação, pois sem uma conexão com o banco de dados, a aplicação não pode funcionar corretamente.
	}

	return db
}
