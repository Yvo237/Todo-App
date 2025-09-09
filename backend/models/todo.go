package models

import (
	"time"
)

// Todo entité principale - correspond exactement au diagramme UML
type Todo struct {
	ID          int64     `json:"id"`          // -Long id
	Title       string    `json:"title"`       // -String title
	Description string    `json:"description"` // -String description
	Completed   bool      `json:"completed"`   // -Boolean completed
	CreatedAt   time.Time `json:"createdAt"`   // -LocalDateTime createdAt
	UpdatedAt   time.Time `json:"updatedAt"`   // -LocalDateTime updatedAt
	Priority    Priority  `json:"priority"`    // -Priority priority
}

// Constructeurs selon le diagramme UML
// +Todo() - constructeur par défaut
func NewTodo() *Todo {
	now := time.Now()
	return &Todo{
		Completed: false,
		CreatedAt: now,
		UpdatedAt: now,
		Priority:  MEDIUM,
	}
}

// +Todo(String title, String description) - constructeur avec paramètres
func NewTodoWithParams(title, description string) *Todo {
	todo := NewTodo()
	todo.Title = title
	todo.Description = description
	return todo
}

// Getters - selon le diagramme UML
func (t *Todo) GetID() int64            { return t.ID }
func (t *Todo) GetTitle() string        { return t.Title }
func (t *Todo) GetDescription() string  { return t.Description }
func (t *Todo) IsCompleted() bool       { return t.Completed }
func (t *Todo) GetCreatedAt() time.Time { return t.CreatedAt }
func (t *Todo) GetUpdatedAt() time.Time { return t.UpdatedAt }
func (t *Todo) GetPriority() Priority   { return t.Priority }

// Setters - selon le diagramme UML
func (t *Todo) SetID(id int64)                   { t.ID = id }
func (t *Todo) SetTitle(title string)            { t.Title = title }
func (t *Todo) SetDescription(desc string)       { t.Description = desc }
func (t *Todo) SetCompleted(completed bool)      { t.Completed = completed }
func (t *Todo) SetCreatedAt(createdAt time.Time) { t.CreatedAt = createdAt }
func (t *Todo) SetUpdatedAt(updatedAt time.Time) { t.UpdatedAt = updatedAt }
func (t *Todo) SetPriority(priority Priority)    { t.Priority = priority }

// Méthodes métier selon le diagramme UML
// +markAsCompleted() void
func (t *Todo) MarkAsCompleted() {
	t.Completed = true
	t.UpdatedAt = time.Now()
}

// +markAsIncomplete() void
func (t *Todo) MarkAsIncomplete() {
	t.Completed = false
	t.UpdatedAt = time.Now()
}
