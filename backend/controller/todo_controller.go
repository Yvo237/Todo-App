package controller

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"todo-api/dto"
	"todo-api/service"

	"github.com/gorilla/mux"
)

// TodoController - correspond exactement au diagramme UML
type TodoController struct {
	// -TodoService todoService
	todoService *service.TodoService
}

// Constructeur - +TodoController(TodoService todoService)
func NewTodoController(todoService *service.TodoService) *TodoController {
	return &TodoController{
		todoService: todoService,
	}
}

// +getAllTodos() List<Todo>
func (c *TodoController) GetAllTodos(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	todos := c.todoService.FindAll()

	// Préparation de la réponse HTTP
	c.buildResponse(w, todos, http.StatusOK)
}

// +getTodoById(Long id) Todo
func (c *TodoController) GetTodoByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Validation des données d'entrée
	id, err := c.validateID(r)
	if err != nil {
		c.buildErrorResponse(w, "ID invalide", http.StatusBadRequest)
		return
	}

	todo, err := c.todoService.FindByID(id)
	if err != nil {
		c.buildErrorResponse(w, err.Error(), http.StatusNotFound)
		return
	}

	c.buildResponse(w, todo, http.StatusOK)
}

// +createTodo(TodoRequest request) Todo
func (c *TodoController) CreateTodo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Validation des données d'entrée
	var request dto.TodoRequest
	if err := c.validateRequest(r, &request); err != nil {
		c.buildErrorResponse(w, "Données JSON invalides", http.StatusBadRequest)
		return
	}

	todo, err := c.todoService.Save(&request)
	if err != nil {
		if strings.Contains(err.Error(), "obligatoire") || strings.Contains(err.Error(), "dépasser") {
			c.buildErrorResponse(w, err.Error(), http.StatusBadRequest)
		} else {
			c.buildErrorResponse(w, "Impossible de créer la tâche", http.StatusInternalServerError)
		}
		return
	}

	// Préparation de la réponse HTTP avec statut 201 Created
	c.buildResponse(w, todo, http.StatusCreated)
}

// +updateTodo(Long id, TodoRequest request) Todo
func (c *TodoController) UpdateTodo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	id, err := c.validateID(r)
	if err != nil {
		c.buildErrorResponse(w, "ID invalide", http.StatusBadRequest)
		return
	}

	var request dto.TodoRequest
	if err := c.validateRequest(r, &request); err != nil {
		c.buildErrorResponse(w, "Données JSON invalides", http.StatusBadRequest)
		return
	}

	todo, err := c.todoService.Update(id, &request)
	if err != nil {
		if strings.Contains(err.Error(), "non trouvé") {
			c.buildErrorResponse(w, err.Error(), http.StatusNotFound)
		} else {
			c.buildErrorResponse(w, err.Error(), http.StatusBadRequest)
		}
		return
	}

	c.buildResponse(w, todo, http.StatusOK)
}

// +deleteTodo(Long id) void
func (c *TodoController) DeleteTodo(w http.ResponseWriter, r *http.Request) {
	id, err := c.validateID(r)
	if err != nil {
		c.buildErrorResponse(w, "ID invalide", http.StatusBadRequest)
		return
	}

	if err := c.todoService.Delete(id); err != nil {
		c.buildErrorResponse(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// +markAsCompleted(Long id) Todo
func (c *TodoController) MarkAsCompleted(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	id, err := c.validateID(r)
	if err != nil {
		c.buildErrorResponse(w, "ID invalide", http.StatusBadRequest)
		return
	}

	todo, err := c.todoService.MarkAsCompleted(id)
	if err != nil {
		c.buildErrorResponse(w, err.Error(), http.StatusNotFound)
		return
	}

	c.buildResponse(w, todo, http.StatusOK)
}

// Méthodes utilitaires privées

func (c *TodoController) validateID(r *http.Request) (int64, error) {
	vars := mux.Vars(r)
	return strconv.ParseInt(vars["id"], 10, 64)
}

func (c *TodoController) validateRequest(r *http.Request, request *dto.TodoRequest) error {
	return json.NewDecoder(r.Body).Decode(request)
}

func (c *TodoController) buildResponse(w http.ResponseWriter, data interface{}, status int) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (c *TodoController) buildErrorResponse(w http.ResponseWriter, message string, status int) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}
