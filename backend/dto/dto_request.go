package dto

import (
	"todo-api/models"
)

// TodoRequest DTO - correspond au diagramme UML
type TodoRequest struct {
	Title       string          `json:"title"`       // -String title
	Description string          `json:"description"` // -String description
	Priority    models.Priority `json:"priority"`    // -Priority priority
}

// Constructeur par défaut - +TodoRequest()
func NewTodoRequest() *TodoRequest {
	return &TodoRequest{
		Priority: models.MEDIUM,
	}
}

// Getters selon le diagramme UML
func (tr *TodoRequest) GetTitle() string             { return tr.Title }
func (tr *TodoRequest) GetDescription() string       { return tr.Description }
func (tr *TodoRequest) GetPriority() models.Priority { return tr.Priority }

// Setters selon le diagramme UML
func (tr *TodoRequest) SetTitle(title string)                { tr.Title = title }
func (tr *TodoRequest) SetDescription(description string)    { tr.Description = description }
func (tr *TodoRequest) SetPriority(priority models.Priority) { tr.Priority = priority }

// +toTodo() Todo - conversion vers Todo
func (tr *TodoRequest) ToTodo() *models.Todo {
	todo := models.NewTodo()
	todo.SetTitle(tr.Title)
	todo.SetDescription(tr.Description)
	todo.SetPriority(tr.Priority)
	return todo
}
