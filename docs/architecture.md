# 🏗️ Architecture de l'Application Todo

## Vue d'Ensemble

L'application Todo est construite selon une architecture 3-tiers (Three-Tier Architecture) qui sépare clairement les responsabilités entre la présentation, la logique métier et la persistance des données.

## Diagramme d'Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                        CLIENT (Browser)                        │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │                Frontend (React + TS)                   │   │
│  │  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐      │   │
│  │  │ Components  │ │   Hooks     │ │   Styles    │      │   │
│  │  │             │ │             │ │ (Tailwind)  │      │   │
│  │  └─────────────┘ └─────────────┘ └─────────────┘      │   │
│  └─────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────┘
                                │
                                │ HTTP/HTTPS
                                │ REST API
                                ▼
┌─────────────────────────────────────────────────────────────────┐
│                      BACKEND (Go Server)                       │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │                Presentation Layer                       │   │
│  │  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐      │   │
│  │  │ Controllers │ │   Routes    │ │ Middleware  │      │   │
│  │  │             │ │  (Gorilla)  │ │   (CORS)    │      │   │
│  │  └─────────────┘ └─────────────┘ └─────────────┘      │   │
│  └─────────────────────────────────────────────────────────┘   │
│                                │                               │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │                 Business Layer                          │   │
│  │  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐      │   │
│  │  │  Services   │ │ Validation  │ │   Models    │      │   │
│  │  │             │ │             │ │             │      │   │
│  │  └─────────────┘ └─────────────┘ └─────────────┘      │   │
│  └─────────────────────────────────────────────────────────┘   │
│                                │                               │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │               Persistence Layer                         │   │
│  │  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐      │   │
│  │  │ Repository  │ │   Database  │ │   DTOs      │      │   │
│  │  │  Interface  │ │  (Postgres) │ │             │      │   │
│  │  └─────────────┘ └─────────────┘ └─────────────┘      │   │
│  └─────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────┘
                                │
                                │ SQL
                                ▼
┌─────────────────────────────────────────────────────────────────┐
│                    DATABASE (PostgreSQL)                       │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │                   Data Storage                          │   │
│  │  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐      │   │
│  │  │   Tables    │ │  Indexes    │ │ Constraints │      │   │
│  │  │             │ │             │ │             │      │   │
│  │  └─────────────┘ └─────────────┘ └─────────────┘      │   │
│  └─────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────┘
```

## Couches de l'Architecture

### 1. Couche Présentation (Frontend)

**Technologies :** React 19, TypeScript, Tailwind CSS, Vite

**Responsabilités :**
- Interface utilisateur interactive
- Gestion des états locaux
- Communication avec l'API backend
- Validation côté client
- Responsive design

**Composants Principaux :**
```typescript
// Structure des composants
TodoApp (Principal)
├── Formulaire d'ajout
├── Filtres et recherche
├── Statistiques
├── Liste des tâches
│   ├── TodoItem (individuel)
│   └── Actions (modifier/supprimer)
└── Mode sombre/clair
```

### 2. Couche Métier (Backend - Services)

**Technologies :** Go, Gorilla Mux, Validation

**Responsabilités :**
- Logique métier des tâches
- Validation des données
- Orchestration des opérations
- Gestion des erreurs métier
- Logging des opérations

**Services Principaux :**
```go
// TodoService - Logique métier
type TodoService struct {
    todoRepository repository.TodoRepository
}

// Méthodes métier
- FindAll() []*Todo
- FindByID(id int64) (*Todo, error)
- Save(request *TodoRequest) (*Todo, error)
- Update(id int64, request *TodoRequest) (*Todo, error)
- Delete(id int64) error
- MarkAsCompleted(id int64) (*Todo, error)
- validateTodo(request *TodoRequest) error
```

### 3. Couche Persistance (Backend - Repository)

**Technologies :** Go, PostgreSQL, Interface Pattern

**Responsabilités :**
- Abstraction de l'accès aux données
- Implémentation des opérations CRUD
- Support multi-SGBD (PostgreSQL, MySQL, InMemory)
- Gestion des transactions

**Pattern Repository :**
```go
// Interface Repository
type TodoRepository interface {
    FindAll() []*Todo
    FindByID(id int64) (*Todo, error)
    Save(todo *Todo) *Todo
    DeleteByID(id int64) error
}

// Implémentations
- SqlTodoRepository (PostgreSQL/MySQL)
- InMemoryTodoRepository (Développement/Test)
```

## Flux de Données

### 1. Création d'une Tâche

```mermaid
sequenceDiagram
    participant U as Utilisateur
    participant F as Frontend
    participant C as Controller
    participant S as Service
    participant R as Repository
    participant DB as Database

    U->>F: Saisit les données
    F->>F: Validation côté client
    F->>C: POST /api/todos
    C->>C: Validation des données
    C->>S: Save(todoRequest)
    S->>S: Validation métier
    S->>R: Save(todo)
    R->>DB: INSERT INTO todos
    DB-->>R: Todo créé
    R-->>S: Todo avec ID
    S-->>C: Todo créé
    C-->>F: 201 Created + Todo
    F-->>U: Affichage de la tâche
```

### 2. Récupération des Tâches

```mermaid
sequenceDiagram
    participant U as Utilisateur
    participant F as Frontend
    participant C as Controller
    participant S as Service
    participant R as Repository
    participant DB as Database

    U->>F: Charge la page
    F->>C: GET /api/todos
    C->>S: FindAll()
    S->>R: FindAll()
    R->>DB: SELECT * FROM todos
    DB-->>R: Liste des todos
    R-->>S: []*Todo
    S-->>C: []*Todo
    C-->>F: 200 OK + JSON
    F-->>U: Affichage de la liste
```

## Modèle de Données

### Entité Todo

```go
type Todo struct {
    ID          int64     `json:"id"`
    Title       string    `json:"title"`
    Description string    `json:"description"`
    Completed   bool      `json:"completed"`
    CreatedAt   time.Time `json:"createdAt"`
    UpdatedAt   time.Time `json:"updatedAt"`
    Priority    Priority  `json:"priority"`
}
```

### Enumération Priority

```go
type Priority string

const (
    LOW    Priority = "LOW"
    MEDIUM Priority = "MEDIUM"
    HIGH   Priority = "HIGH"
    URGENT Priority = "URGENT"
)
```

### Schéma de Base de Données

```sql
CREATE TABLE todos (
    id SERIAL PRIMARY KEY,
    title VARCHAR(100) NOT NULL,
    description TEXT,
    completed BOOLEAN DEFAULT FALSE,
    priority VARCHAR(10) NOT NULL CHECK (priority IN ('LOW', 'MEDIUM', 'HIGH', 'URGENT')),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_todos_priority ON todos(priority);
CREATE INDEX idx_todos_completed ON todos(completed);
CREATE INDEX idx_todos_created_at ON todos(created_at);
```

## Patterns de Conception Utilisés

### 1. Pattern Repository
- **Objectif :** Abstraire l'accès aux données
- **Avantages :** Testabilité, flexibilité, séparation des responsabilités
- **Implémentation :** Interface + implémentations concrètes

### 2. Pattern DTO (Data Transfer Object)
- **Objectif :** Structurer les données d'échange
- **Avantages :** Validation, versioning, découplage
- **Implémentation :** TodoRequest pour les entrées API

### 3. Pattern Service Layer
- **Objectif :** Encapsuler la logique métier
- **Avantages :** Réutilisabilité, testabilité, maintenabilité
- **Implémentation :** TodoService avec validation métier

### 4. Pattern Controller
- **Objectif :** Gérer les requêtes HTTP
- **Avantages :** Séparation des responsabilités, testabilité
- **Implémentation :** TodoController avec gestion des erreurs HTTP

## Sécurité

### 1. Validation des Données
- **Côté Client :** Validation immédiate de l'UX
- **Côté Serveur :** Validation obligatoire pour la sécurité
- **Contrôles :** Longueur, format, valeurs autorisées

### 2. Gestion des Erreurs
- **Codes HTTP :** Utilisation appropriée des codes de statut
- **Messages :** Messages d'erreur informatifs mais sécurisés
- **Logging :** Traçabilité des erreurs sans exposition de données sensibles

### 3. CORS
- **Configuration :** Autorisation des origines spécifiques
- **Méthodes :** Limitation aux méthodes nécessaires
- **Headers :** Gestion des headers personnalisés

## Performance

### 1. Frontend
- **Lazy Loading :** Chargement à la demande
- **Memoization :** Optimisation des re-rendus
- **Bundle Splitting :** Division du code JavaScript
- **Caching :** Mise en cache des ressources statiques

### 2. Backend
- **Goroutines :** Concurrence native Go
- **Connection Pooling :** Réutilisation des connexions DB
- **Indexing :** Index sur les colonnes fréquemment requêtées
- **Caching :** Mise en cache des requêtes fréquentes

### 3. Base de Données
- **Index :** Optimisation des requêtes
- **Constraints :** Intégrité des données
- **Connection Pooling :** Gestion efficace des connexions

## Scalabilité

### 1. Horizontal Scaling
- **Load Balancer :** Distribution des requêtes
- **Stateless Backend :** Pas de session serveur
- **Database Replication :** Lecture/écriture séparées

### 2. Vertical Scaling
- **Resource Monitoring :** Surveillance des performances
- **Optimization :** Amélioration continue du code
- **Caching :** Réduction de la charge base de données

## Monitoring et Observabilité

### 1. Logging
- **Structured Logging :** Format JSON pour l'analyse
- **Log Levels :** DEBUG, INFO, WARN, ERROR
- **Context :** Informations de contexte dans les logs

### 2. Health Checks
- **Endpoint :** `/health` pour la surveillance
- **Database :** Vérification de la connectivité
- **Dependencies :** Contrôle des services externes

### 3. Métriques
- **Performance :** Temps de réponse, débit
- **Business :** Nombre de tâches créées, complétées
- **Errors :** Taux d'erreur, types d'erreurs

## Évolutivité

### 1. Ajout de Fonctionnalités
- **Modularité :** Architecture modulaire
- **Interfaces :** Contrats clairs entre les couches
- **Tests :** Couverture de tests pour la confiance

### 2. Changements de Technologie
- **Abstraction :** Interfaces pour les dépendances
- **Configuration :** Paramétrage externe
- **Containerisation :** Isolation des environnements

### 3. Intégration
- **API REST :** Interface standardisée
- **Webhooks :** Notifications en temps réel
- **GraphQL :** Alternative flexible à REST

---

*Cette architecture garantit la maintenabilité, la testabilité et l'évolutivité de l'application Todo.*
