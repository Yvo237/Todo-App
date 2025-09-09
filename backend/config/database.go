package config

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql" // MySQL driver
	_ "github.com/lib/pq"              // PostgreSQL driver
)

// DatabaseConfig structure de configuration
type DatabaseConfig struct {
	Driver   string
	Host     string
	Port     string
	Username string
	Password string
	Database string
	SSLMode  string
}

// Database instance globale (singleton pattern)
var db *sql.DB

// InitDatabase initialise la connexion à la base de données
func InitDatabase() (*sql.DB, error) {
	config := getDatabaseConfig()

	var err error
	var dsn string

	switch config.Driver {
	case "postgres":
		dsn = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
			config.Host, config.Port, config.Username, config.Password, config.Database, config.SSLMode)
	case "mysql":
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
			config.Username, config.Password, config.Host, config.Port, config.Database)
	default:
		return nil, fmt.Errorf("driver de base de données non supporté: %s", config.Driver)
	}

	db, err = sql.Open(config.Driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("erreur lors de l'ouverture de la base de données: %v", err)
	}

	// Configuration du pool de connexions
	db.SetMaxOpenConns(25)                 // Maximum 25 connexions ouvertes
	db.SetMaxIdleConns(5)                  // Maximum 5 connexions inactives
	db.SetConnMaxLifetime(5 * time.Minute) // Durée de vie max d'une connexion

	// Test de la connexion
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("impossible de se connecter à la base de données: %v", err)
	}

	log.Printf("✅ Connexion à la base de données %s établie", config.Driver)

	// Création des tables si elles n'existent pas
	if err := createTables(db, config.Driver); err != nil {
		return nil, fmt.Errorf("erreur lors de la création des tables: %v", err)
	}

	return db, nil
}

// GetDatabase retourne l'instance de la base de données
func GetDatabase() *sql.DB {
	return db
}

// CloseDatabase ferme la connexion à la base de données
func CloseDatabase() error {
	if db != nil {
		log.Println("🔌 Fermeture de la connexion à la base de données")
		return db.Close()
	}
	return nil
}

// getDatabaseConfig lit la configuration depuis les variables d'environnement
func getDatabaseConfig() *DatabaseConfig {
	return &DatabaseConfig{
		Driver:   getEnvWithDefault("DB_DRIVER", "postgres"),
		Host:     getEnvWithDefault("DB_HOST", "localhost"),
		Port:     getEnvWithDefault("DB_PORT", "5432"),
		Username: getEnvWithDefault("DB_USERNAME", "postgres"),
		Password: getEnvWithDefault("DB_PASSWORD", "password"),
		Database: getEnvWithDefault("DB_DATABASE", "todo_db"),
		SSLMode:  getEnvWithDefault("DB_SSLMODE", "disable"),
	}
}

// getEnvWithDefault retourne la variable d'environnement ou une valeur par défaut
func getEnvWithDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// createTables crée les tables nécessaires
func createTables(db *sql.DB, driver string) error {
	switch driver {
	case "postgres":
		createTable := `
		CREATE TABLE IF NOT EXISTS todos (
			id SERIAL PRIMARY KEY,
			title VARCHAR(100) NOT NULL,
			description TEXT,
			completed BOOLEAN NOT NULL DEFAULT FALSE,
			created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
			priority VARCHAR(10) NOT NULL DEFAULT 'MEDIUM'
		);
		`
		if _, err := db.Exec(createTable); err != nil {
			return fmt.Errorf("erreur lors de la création de la table todos: %v", err)
		}

		// Création des index séparément
		indexes := []string{
			"CREATE INDEX IF NOT EXISTS idx_todos_completed ON todos(completed);",
			"CREATE INDEX IF NOT EXISTS idx_todos_priority ON todos(priority);",
			"CREATE INDEX IF NOT EXISTS idx_todos_created_at ON todos(created_at);",
		}
		for _, idx := range indexes {
			if _, err := db.Exec(idx); err != nil {
				return fmt.Errorf("erreur lors de la création de l'index: %v", err)
			}
		}

	case "mysql":
		createTodoTable := `
		CREATE TABLE IF NOT EXISTS todos (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			title VARCHAR(100) NOT NULL,
			description TEXT,
			completed BOOLEAN NOT NULL DEFAULT FALSE,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			priority ENUM('LOW', 'MEDIUM', 'HIGH', 'URGENT') NOT NULL DEFAULT 'MEDIUM',
			
			INDEX idx_todos_completed (completed),
			INDEX idx_todos_priority (priority),
			INDEX idx_todos_created_at (created_at)
		);
		`
		if _, err := db.Exec(createTodoTable); err != nil {
			return fmt.Errorf("erreur lors de la création de la table todos: %v", err)
		}
	default:
		return fmt.Errorf("driver non supporté pour la création des tables: %s", driver)
	}

	log.Println("✅ Tables créées avec succès")
	return nil
}
