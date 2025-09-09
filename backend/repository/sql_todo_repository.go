package repository

import (
	"database/sql"
	"fmt"
	"log"
	"time"
	"todo-api/models"
)

// SqlTodoRepository implémentation SQL du TodoRepository
type SqlTodoRepository struct {
	db *sql.DB
}

// NewSqlTodoRepository constructeur
func NewSqlTodoRepository(db *sql.DB) TodoRepository {
	return &SqlTodoRepository{db: db}
}

// FindAll implémente TodoRepository.FindAll
func (r *SqlTodoRepository) FindAll() []*models.Todo {
	query := `
		SELECT id, title, description, completed, created_at, updated_at, priority 
		FROM todos 
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		log.Printf("Erreur lors de la récupération des todos: %v", err)
		return []*models.Todo{}
	}
	defer rows.Close()

	var todos []*models.Todo
	for rows.Next() {
		todo := &models.Todo{}
		var priority string

		err := rows.Scan(
			&todo.ID,
			&todo.Title,
			&todo.Description,
			&todo.Completed,
			&todo.CreatedAt,
			&todo.UpdatedAt,
			&priority,
		)
		if err != nil {
			log.Printf("Erreur lors du scan d'un todo: %v", err)
			continue
		}

		todo.Priority = models.Priority(priority)
		todos = append(todos, todo)
	}

	return todos
}

// FindByID implémente TodoRepository.FindByID
func (r *SqlTodoRepository) FindByID(id int64) (*models.Todo, error) {
	query := `
		SELECT id, title, description, completed, created_at, updated_at, priority 
		FROM todos 
		WHERE id = $1
	`

	todo := &models.Todo{}
	var priority string

	err := r.db.QueryRow(query, id).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Description,
		&todo.Completed,
		&todo.CreatedAt,
		&todo.UpdatedAt,
		&priority,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("todo avec ID %d non trouvé", id)
		}
		return nil, fmt.Errorf("erreur lors de la récupération du todo: %v", err)
	}

	todo.Priority = models.Priority(priority)
	return todo, nil
}

// Save implémente TodoRepository.Save
func (r *SqlTodoRepository) Save(todo *models.Todo) *models.Todo {
	if todo.ID == 0 {
		// Insertion d'un nouveau todo
		query := `
			INSERT INTO todos (title, description, completed, created_at, updated_at, priority)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id
		`

		err := r.db.QueryRow(
			query,
			todo.Title,
			todo.Description,
			todo.Completed,
			todo.CreatedAt,
			todo.UpdatedAt,
			string(todo.Priority),
		).Scan(&todo.ID)

		if err != nil {
			log.Printf("Erreur lors de l'insertion du todo: %v", err)
			return todo
		}
	} else {
		// Mise à jour d'un todo existant
		query := `
			UPDATE todos 
			SET title = $1, description = $2, completed = $3, updated_at = $4, priority = $5
			WHERE id = $6
		`

		_, err := r.db.Exec(
			query,
			todo.Title,
			todo.Description,
			todo.Completed,
			time.Now(),
			string(todo.Priority),
			todo.ID,
		)

		if err != nil {
			log.Printf("Erreur lors de la mise à jour du todo: %v", err)
		}
	}

	return todo
}

// DeleteByID implémente TodoRepository.DeleteByID
func (r *SqlTodoRepository) DeleteByID(id int64) error {
	query := "DELETE FROM todos WHERE id = $1"

	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("erreur lors de la suppression: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("erreur lors de la vérification de la suppression: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("todo avec ID %d non trouvé", id)
	}

	return nil
}

// FindByCompleted implémente TodoRepository.FindByCompleted
func (r *SqlTodoRepository) FindByCompleted(completed bool) []*models.Todo {
	query := `
		SELECT id, title, description, completed, created_at, updated_at, priority 
		FROM todos 
		WHERE completed = $1 
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query, completed)
	if err != nil {
		log.Printf("Erreur lors de la recherche par statut: %v", err)
		return []*models.Todo{}
	}
	defer rows.Close()

	var todos []*models.Todo
	for rows.Next() {
		todo := &models.Todo{}
		var priority string

		err := rows.Scan(
			&todo.ID,
			&todo.Title,
			&todo.Description,
			&todo.Completed,
			&todo.CreatedAt,
			&todo.UpdatedAt,
			&priority,
		)
		if err != nil {
			continue
		}

		todo.Priority = models.Priority(priority)
		todos = append(todos, todo)
	}

	return todos
}

// FindByPriority implémente TodoRepository.FindByPriority
func (r *SqlTodoRepository) FindByPriority(priority models.Priority) []*models.Todo {
	query := `
		SELECT id, title, description, completed, created_at, updated_at, priority 
		FROM todos 
		WHERE priority = $1 
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query, string(priority))
	if err != nil {
		log.Printf("Erreur lors de la recherche par priorité: %v", err)
		return []*models.Todo{}
	}
	defer rows.Close()

	var todos []*models.Todo
	for rows.Next() {
		todo := &models.Todo{}
		var priorityStr string

		err := rows.Scan(
			&todo.ID,
			&todo.Title,
			&todo.Description,
			&todo.Completed,
			&todo.CreatedAt,
			&todo.UpdatedAt,
			&priorityStr,
		)
		if err != nil {
			continue
		}

		todo.Priority = models.Priority(priorityStr)
		todos = append(todos, todo)
	}

	return todos
}
