package repository

import (
	"fmt"
	"sync"
	"todo-api/models"
)

// TodoRepository interface - correspond exactement au diagramme UML
type TodoRepository interface {
	// +findAll() List<Todo>
	FindAll() []*models.Todo

	// +findById(Long id) Optional<Todo>
	FindByID(id int64) (*models.Todo, error)

	// +save(Todo todo) Todo
	Save(todo *models.Todo) *models.Todo

	// +deleteById(Long id) void
	DeleteByID(id int64) error

	// +findByCompleted(Boolean completed) List<Todo>
	FindByCompleted(completed bool) []*models.Todo

	// +findByPriority(Priority priority) List<Todo>
	FindByPriority(priority models.Priority) []*models.Todo
}

// InMemoryTodoRepository - implémentation concrète
type InMemoryTodoRepository struct {
	todos  []*models.Todo
	nextID int64
	mutex  sync.RWMutex // Thread safety
}

// Constructeur
func NewInMemoryTodoRepository() TodoRepository {
	return &InMemoryTodoRepository{
		todos:  make([]*models.Todo, 0),
		nextID: 1,
	}
}

// Implémentation des méthodes de l'interface

func (r *InMemoryTodoRepository) FindAll() []*models.Todo {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	// Retourner une copie pour éviter les modifications externes
	result := make([]*models.Todo, len(r.todos))
	copy(result, r.todos)
	return result
}

func (r *InMemoryTodoRepository) FindByID(id int64) (*models.Todo, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	for _, todo := range r.todos {
		if todo.GetID() == id {
			// Retourner une copie
			todoCopy := *todo
			return &todoCopy, nil
		}
	}
	return nil, fmt.Errorf("todo avec ID %d non trouvé", id)
}

func (r *InMemoryTodoRepository) Save(todo *models.Todo) *models.Todo {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if todo.GetID() == 0 {
		// Nouveau todo - génération d'ID
		todo.SetID(r.nextID)
		r.nextID++
		r.todos = append(r.todos, todo)
	} else {
		// Mise à jour d'un todo existant
		for i, existing := range r.todos {
			if existing.GetID() == todo.GetID() {
				r.todos[i] = todo
				break
			}
		}
	}

	// Retourner une copie
	todoCopy := *todo
	return &todoCopy
}

func (r *InMemoryTodoRepository) DeleteByID(id int64) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	for i, todo := range r.todos {
		if todo.GetID() == id {
			r.todos = append(r.todos[:i], r.todos[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("todo avec ID %d non trouvé", id)
}

func (r *InMemoryTodoRepository) FindByCompleted(completed bool) []*models.Todo {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	var result []*models.Todo
	for _, todo := range r.todos {
		if todo.IsCompleted() == completed {
			todoCopy := *todo
			result = append(result, &todoCopy)
		}
	}
	return result
}

func (r *InMemoryTodoRepository) FindByPriority(priority models.Priority) []*models.Todo {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	var result []*models.Todo
	for _, todo := range r.todos {
		if todo.GetPriority() == priority {
			todoCopy := *todo
			result = append(result, &todoCopy)
		}
	}
	return result
}
