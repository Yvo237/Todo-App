package main

import (
	"encoding/json"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
	"github.com/jackc/pgx/v5"
	"todo-api/config"
	"todo-api/controller"
	"todo-api/dto"
	"todo-api/middleware"
	"todo-api/models"
	"todo-api/repository"
	"todo-api/service"

	"github.com/gorilla/mux"
)

func main() {

	conn, err := pgx.Connect(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("Failed to connect to the database: %v", err)
	}
	defer conn.Close(context.Background())

	// Example query to test connection
	var version string
	if err := conn.QueryRow(context.Background(), "SELECT version()").Scan(&version); err != nil {
		log.Fatalf("Query failed: %v", err)
	}

	log.Println("Connected to:", version)
}

	// Initialisation de la base de données
	db, err := config.InitDatabase()
	useInMemory := os.Getenv("USE_INMEMORY") == "true"
	if err != nil {
		if useInMemory {
			log.Printf(" Base de données indisponible (%v). Bascule en mémoire (USE_INMEMORY=true)", err)
		} else {
			log.Fatal(" Erreur d'initialisation de la base de données:", err)
		}
	}
	// Fermer la base à la fin et loguer une erreur éventuelle
	defer func() {
		if err := config.CloseDatabase(); err != nil {
			log.Printf(" Erreur lors de la fermeture de la base de données: %v", err)
		}
	}()

	// Injection de dépendances
	var todoRepository repository.TodoRepository
	if useInMemory || db == nil {
		todoRepository = repository.NewInMemoryTodoRepository()
		log.Println(" Repository: InMemory")
	} else {
		todoRepository = repository.NewSqlTodoRepository(db)
		log.Println(" Repository: SQL")
	}

	todoService := service.NewTodoService(todoRepository)
	todoController := controller.NewTodoController(todoService)

	// Initialiser les données d'exemple seulement si la base est vide
	initSampleDataIfEmpty(todoService)

	// Configuration des routes
	router := setupRoutes(todoController)

	// Ajout du middleware de logging
	router.Use(loggingMiddleware)

	// Appliquer le middleware CORS
	handler := middleware.EnableCORS(router)

	printStartupInfo()

	// Démarrage du serveur
	log.Fatal(http.ListenAndServe(":8080", handler))
}

func setupRoutes(controller *controller.TodoController) *mux.Router {
	router := mux.NewRouter()

	api := router.PathPrefix("/api").Subrouter()
	api.HandleFunc("/todos", controller.GetAllTodos).Methods("GET")
	api.HandleFunc("/todos", controller.CreateTodo).Methods("POST")
	api.HandleFunc("/todos/{id}", controller.GetTodoByID).Methods("GET")
	api.HandleFunc("/todos/{id}", controller.UpdateTodo).Methods("PUT")
	api.HandleFunc("/todos/{id}", controller.DeleteTodo).Methods("DELETE")
	api.HandleFunc("/todos/{id}/completed", controller.MarkAsCompleted).Methods("PUT")

	router.HandleFunc("/health", healthCheck).Methods("GET")

	return router
}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	response := map[string]interface{}{
		"status":       "OK",
		"message":      "Todo API opérationnelle - Architecture 3 tiers",
		"time":         time.Now(),
		"architecture": "Repository -> Service -> Controller",
	}
	json.NewEncoder(w).Encode(response)
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s %s", r.RemoteAddr, r.Method, r.URL)
		next.ServeHTTP(w, r)
	})
}

func initSampleDataIfEmpty(todoService *service.TodoService) {
	// Vérifier si la base de données contient déjà des tâches
	todos := todoService.FindAll()
	// Si des tâches existent déjà, ne pas ajouter les données d'exemple
	if len(todos) > 0 {
		log.Println(" Tâches existantes trouvées, données d'exemple ignorées")
		return
	}

	sampleTodos := []*dto.TodoRequest{
		{
			Title:       "Étudier l'architecture 3-tiers",
			Description: "Comprendre la séparation Repository/Service/Controller",
			Priority:    models.HIGH,
		},
		{
			Title:       "Implémenter le pattern Repository",
			Description: "Créer l'interface et l'implémentation en mémoire",
			Priority:    models.MEDIUM,
		},
		{
			Title:       "Ajouter la validation métier",
			Description: "Implémenter la validation dans la couche Service",
			Priority:    models.LOW,
		},
	}

	for _, todoReq := range sampleTodos {
		_, err := todoService.Save(todoReq)
		if err != nil {
			log.Printf(" Erreur lors de l'initialisation: %v", err)
		}
	}
	log.Println(" Données d'exemple initialisées")
}

func printStartupInfo() {
	fmt.Println(" Architecture 3-tiers respectée:")
	fmt.Println("    Couche Présentation : TodoController")
	fmt.Println("    Couche Métier       : TodoService")
	fmt.Println("   Couche Persistance  : TodoRepository")
	fmt.Println()
	fmt.Println(" Serveur Todo API démarré sur http://localhost:8080")
	fmt.Println(" Endpoints disponibles:")
	fmt.Println("   GET    /api/todos              - Lister toutes les tâches")
	fmt.Println("   POST   /api/todos              - Créer une tâche")
	fmt.Println("   GET    /api/todos/{id}         - Obtenir une tâche")
	fmt.Println("   PUT    /api/todos/{id}         - Mettre à jour une tâche")
	fmt.Println("   DELETE /api/todos/{id}         - Supprimer une tâche")
	fmt.Println("   PUT    /api/todos/{id}/completed - Marquer comme terminée")
	fmt.Println("   GET    /health                 - Vérification de santé")
	fmt.Println()
}