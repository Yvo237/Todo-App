package service

import (
	"fmt"
	"log"
	"strings"
	"time"
	"todo-api/dto"
	"todo-api/models"
	"todo-api/repository"
)

// correspond exactement au diagramme UML
type TodoService struct {
	// -TodoRepository todoRepository
	todoRepository repository.TodoRepository
}

// Constructeur - +TodoService(TodoRepository todoRepository)
func NewTodoService(todoRepository repository.TodoRepository) *TodoService {
	return &TodoService{
		todoRepository: todoRepository,
	}
}

// +findAll() List<Todo>
func (s *TodoService) FindAll() []*models.Todo {
	return s.todoRepository.FindAll()
}

// +findById(Long id) Todo
func (s *TodoService) FindByID(id int64) (*models.Todo, error) {
	return s.todoRepository.FindByID(id)
}

// +save(Todo todo) Todo
func (s *TodoService) Save(todoRequest *dto.TodoRequest) (*models.Todo, error) {
	// +validateTodo(Todo todo) void
	if err := s.validateTodo(todoRequest); err != nil {
		return nil, err
	}

	// Conversion TodoRequest vers Todo
	todo := todoRequest.ToTodo()

	// Attribution des timestamps (logique métier)
	now := time.Now()
	todo.SetCreatedAt(now)
	todo.SetUpdatedAt(now)
	todo.SetCompleted(false)

	// Sauvegarde via repository
	savedTodo := s.todoRepository.Save(todo)

	// Log de l'opération (comme dans le diagramme de séquence)
	log.Printf("Nouvelle tâche créée: %d - %s", savedTodo.GetID(), savedTodo.GetTitle())

	return savedTodo, nil
}

// +update(Long id, Todo todo) Todo
func (s *TodoService) Update(id int64, todoRequest *dto.TodoRequest) (*models.Todo, error) {
	// Vérifier l'existence
	existing, err := s.todoRepository.FindByID(id)
	if err != nil {
		return nil, err
	}

	// Validation
	if err := s.validateTodo(todoRequest); err != nil {
		return nil, err
	}

	// Mise à jour des champs modifiables
	existing.SetTitle(todoRequest.GetTitle())
	existing.SetDescription(todoRequest.GetDescription())
	existing.SetPriority(todoRequest.GetPriority())
	existing.SetUpdatedAt(time.Now())

	return s.todoRepository.Save(existing), nil
}

// +delete(Long id) void
func (s *TodoService) Delete(id int64) error {
	return s.todoRepository.DeleteByID(id)
}

// +markAsCompleted(Long id) Todo
func (s *TodoService) MarkAsCompleted(id int64) (*models.Todo, error) {
	todo, err := s.todoRepository.FindByID(id)
	if err != nil {
		return nil, err
	}

	// Utilisation de la méthode métier de l'entité
	todo.MarkAsCompleted()

	return s.todoRepository.Save(todo), nil
}

// +validateTodo(Todo todo) void - validation métier
func (s *TodoService) validateTodo(todoRequest *dto.TodoRequest) error {
	// Validation du titre
	if strings.TrimSpace(todoRequest.GetTitle()) == "" {
		return fmt.Errorf("le titre est obligatoire")
	}

	if len(todoRequest.GetTitle()) > 100 {
		return fmt.Errorf("le titre ne peut pas dépasser 100 caractères")
	}

	// Validation de la description
	if len(todoRequest.GetDescription()) > 500 {
		return fmt.Errorf("la description ne peut pas dépasser 500 caractères")
	}

	// Validation de la priorité
	if todoRequest.GetPriority() != "" && !todoRequest.GetPriority().IsValid() {
		return fmt.Errorf("priorité invalide. Valeurs acceptées: LOW, MEDIUM, HIGH, URGENT")
	}

	return nil
}
