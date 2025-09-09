# 📋 Todo Application - Documentation Complète

## Table des matières
1. [Introduction](#introduction)
2. [Architecture et Stack Technique](#architecture-et-stack-technique)
3. [Fonctionnalités](#fonctionnalités)
4. [Structure du Projet](#structure-du-projet)
5. [Guide d'Installation](#guide-dinstallation)
6. [Mode d'Emploi](#mode-demploi)
7. [API Documentation](#api-documentation)
8. [Déploiement](#déploiement)
9. [Développement](#développement)
10. [Contributions](#contributions)

---

## Introduction

Cette application Todo est une solution complète de gestion de tâches développée avec une architecture moderne et robuste. Elle permet aux utilisateurs de créer, organiser, filtrer et suivre leurs tâches quotidiennes avec une interface utilisateur intuitive et responsive.

### Objectifs du Projet
- **Gestion efficace des tâches** : Création, modification, suppression et suivi des tâches
- **Organisation par priorité** : Système de priorités (Faible, Moyenne, Élevée, Urgente)
- **Interface moderne** : Design responsive avec mode sombre/clair
- **Architecture robuste** : Implémentation des bonnes pratiques de développement
- **Déploiement simplifié** : Containerisation avec Docker

### Public Cible
- Développeurs souhaitant comprendre une architecture 3-tiers
- Utilisateurs cherchant un gestionnaire de tâches simple et efficace
- Étudiants en développement web full-stack

---

## Architecture et Stack Technique

### Choix de la Stack Technique

#### Backend - Go (Golang)
**Raisons du choix :**
- **Performance** : Go offre des performances exceptionnelles pour les API REST
- **Simplicité** : Syntaxe claire et concis, facilitant la maintenance
- **Concurrence** : Gestion native des goroutines pour une haute performance
- **Compilation** : Binaire unique, déploiement simplifié
- **Écosystème** : Bibliothèques robustes pour les API web

#### Frontend - React + TypeScript
**Raisons du choix :**
- **React** : Bibliothèque UI moderne avec un écosystème riche
- **TypeScript** : Typage statique pour réduire les erreurs et améliorer la maintenabilité
- **Vite** : Outil de build ultra-rapide pour le développement
- **Tailwind CSS** : Framework CSS utilitaire pour un design cohérent et responsive

#### Base de Données - PostgreSQL
**Raisons du choix :**
- **Fiabilité** : Base de données relationnelle robuste et fiable
- **Performance** : Optimisée pour les requêtes complexes
- **Standards** : Conformité SQL standard
- **Évolutivité** : Support des grandes quantités de données

#### Containerisation - Docker
**Raisons du choix :**
- **Portabilité** : Fonctionne sur tous les environnements
- **Isolation** : Environnements de développement et production identiques
- **Simplicité** : Déploiement en une commande
- **Scalabilité** : Facilite la montée en charge

### Architecture 3-Tiers

L'application respecte l'architecture 3-tiers, séparant clairement les responsabilités :

```
┌─────────────────────────────────────────┐
│           COUCHE PRÉSENTATION           │
│         (React + TypeScript)            │
│     - Interface utilisateur             │
│     - Gestion des états                 │
│     - Communication API                 │
└─────────────────────────────────────────┘
                    │
                    ▼
┌─────────────────────────────────────────┐
│            COUCHE MÉTIER                │
│           (Go Services)                 │
│     - Logique métier                    │
│     - Validation des données            │
│     - Orchestration des opérations     │
└─────────────────────────────────────────┘
                    │
                    ▼
┌─────────────────────────────────────────┐
│          COUCHE PERSISTANCE             │
│        (Repository Pattern)             │
│     - Accès aux données                 │
│     - Abstraction de la base            │
│     - Support multi-SGBD                │
└─────────────────────────────────────────┘
```

---

## Fonctionnalités

### Fonctionnalités Principales
- ✅ **CRUD Complet** : Création, lecture, mise à jour, suppression des tâches
- 🎯 **Gestion des Priorités** : 4 niveaux (Faible, Moyenne, Élevée, Urgente)
- 🔍 **Recherche et Filtrage** : Recherche textuelle et filtres par statut/priorité
- 🌙 **Mode Sombre/Clair** : Interface adaptative avec persistance des préférences
- 📊 **Statistiques** : Tableau de bord avec métriques en temps réel
- ✏️ **Édition Inline** : Modification directe des tâches
- 📱 **Responsive Design** : Interface adaptée à tous les écrans

### Fonctionnalités Avancées
- 🔄 **Synchronisation Temps Réel** : Mise à jour instantanée de l'interface
- 💾 **Persistance Locale** : Sauvegarde des préférences utilisateur
- 🚀 **Performance Optimisée** : Chargement rapide et interface fluide
- 🛡️ **Validation Robuste** : Contrôles de saisie côté client et serveur
- 🔧 **Mode Développement** : Support des environnements de développement

---

## Structure du Projet

```
todo-app/
├── 📁 backend/                    # API Go
│   ├── 📁 config/                 # Configuration base de données
│   ├── 📁 controller/             # Couche présentation (API)
│   ├── 📁 dto/                    # Data Transfer Objects
│   ├── 📁 models/                 # Entités métier
│   ├── 📁 repository/             # Couche persistance
│   ├── 📁 service/                # Couche métier
│   ├── 📄 main.go                 # Point d'entrée
│   ├── 📄 go.mod                  # Dépendances Go
│   └── 📄 Dockerfile              # Image Docker backend
├── 📁 frontend/                   # Interface React
│   ├── 📁 src/
│   │   ├── 📁 components/         # Composants React
│   │   ├── 📄 App.tsx             # Composant principal
│   │   └── 📄 main.tsx            # Point d'entrée
│   ├── 📄 package.json            # Dépendances Node.js
│   ├── 📄 vite.config.ts          # Configuration Vite
│   └── 📄 Dockerfile              # Image Docker frontend
├── 📁 docs/                       # Documentation
├── 📄 docker-compose.yml          # Orchestration des services
└── 📄 README.md                   # Documentation principale
```

### Détail des Couches

#### Backend (Go)
- **Controller** : Gestion des requêtes HTTP et réponses
- **Service** : Logique métier et validation
- **Repository** : Abstraction de l'accès aux données
- **Models** : Entités métier avec méthodes
- **DTO** : Objets de transfert de données

#### Frontend (React + TypeScript)
- **Components** : Composants réutilisables
- **Hooks** : Gestion d'état et effets
- **Types** : Définitions TypeScript
- **Styling** : Tailwind CSS avec mode sombre

---

## Guide d'Installation

### Prérequis
- Docker et Docker Compose
- Git

### Installation Rapide

1. **Cloner le projet**
```bash
git clone <url-du-repo>
cd todo-app
```

2. **Lancer l'application**
```bash
docker-compose up --build
```

3. **Accéder à l'application**
- Frontend : http://localhost
- Backend API : http://localhost:8080
- Health Check : http://localhost:8080/health

### Installation en Mode Développement

#### Backend
```bash
cd backend
go mod download
go run main.go
```

#### Frontend
```bash
cd frontend
npm install
npm run dev
```

### Variables d'Environnement

#### Backend
```env
DB_DRIVER=postgres
DB_HOST=localhost
DB_PORT=5432
DB_USERNAME=postgres
DB_PASSWORD=password
DB_DATABASE=todo_db
DB_SSLMODE=disable
USE_INMEMORY=false
```

#### Frontend
```env
VITE_API_URL=http://localhost:8080
```

---

## Mode d'Emploi

### Interface Utilisateur

#### Tableau de Bord Principal
- **En-tête** : Titre de l'application et bouton de basculement mode sombre/clair
- **Formulaire d'Ajout** : Création de nouvelles tâches avec titre, description et priorité
- **Filtres** : Recherche textuelle et filtres par statut/priorité
- **Statistiques** : Métriques en temps réel (Total, Terminées, En cours, Urgentes)
- **Liste des Tâches** : Affichage des tâches avec actions disponibles

#### Gestion des Tâches

**Création d'une Tâche :**
1. Saisir le titre (obligatoire)
2. Ajouter une description (optionnelle)
3. Sélectionner la priorité
4. Cliquer sur "Ajouter"

**Modification d'une Tâche :**
1. Cliquer sur l'icône "Modifier" (crayon)
2. Modifier les champs souhaités
3. Cliquer sur "Sauver" ou "Annuler"

**Marquer comme Terminée :**
1. Cliquer sur le **cercle** à gauche de la tâche (il y a un petit point gris à l'intérieur)
2. Le cercle deviendra vert avec une coche ✓
3. La tâche sera automatiquement marquée comme terminée
4. Pour la marquer comme non terminée, cliquer à nouveau sur le cercle vert

**Suppression d'une Tâche :**
1. Cliquer sur l'icône "Supprimer" (poubelle)
2. La tâche sera supprimée définitivement

#### Filtres et Recherche

**Recherche Textuelle :**
- Utiliser la barre de recherche pour filtrer par titre ou description
- La recherche est insensible à la casse

**Filtres par Statut :**
- **Toutes** : Affiche toutes les tâches
- **En cours** : Affiche uniquement les tâches non terminées
- **Terminées** : Affiche uniquement les tâches terminées

**Filtres par Priorité :**
- **Toutes priorités** : Affiche toutes les priorités
- **Faible** : Tâches de priorité faible
- **Moyenne** : Tâches de priorité moyenne
- **Élevée** : Tâches de priorité élevée
- **Urgente** : Tâches de priorité urgente

#### Mode Sombre/Clair
- Cliquer sur l'icône soleil/lune dans l'en-tête
- Les préférences sont sauvegardées localement
- L'interface s'adapte automatiquement

---

## API Documentation

### Endpoints Disponibles

#### Base URL
```
http://localhost:8080/api
```

#### 1. Lister toutes les tâches
```http
GET /api/todos
```

**Réponse :**
```json
[
  {
    "id": 1,
    "title": "Étudier l'architecture 3-tiers",
    "description": "Comprendre la séparation Repository/Service/Controller",
    "priority": "HIGH",
    "completed": false,
    "createdAt": "2024-01-01T10:00:00Z",
    "updatedAt": "2024-01-01T10:00:00Z"
  }
]
```

#### 2. Créer une tâche
```http
POST /api/todos
Content-Type: application/json

{
  "title": "Nouvelle tâche",
  "description": "Description optionnelle",
  "priority": "MEDIUM"
}
```

#### 3. Obtenir une tâche par ID
```http
GET /api/todos/{id}
```

#### 4. Mettre à jour une tâche
```http
PUT /api/todos/{id}
Content-Type: application/json

{
  "title": "Titre modifié",
  "description": "Description modifiée",
  "priority": "HIGH"
}
```

#### 5. Supprimer une tâche
```http
DELETE /api/todos/{id}
```

#### 6. Marquer comme terminée
```http
PUT /api/todos/{id}/completed
```

#### 7. Health Check
```http
GET /health
```

### Codes de Statut HTTP
- `200 OK` : Succès
- `201 Created` : Ressource créée
- `204 No Content` : Suppression réussie
- `400 Bad Request` : Données invalides
- `404 Not Found` : Ressource non trouvée
- `500 Internal Server Error` : Erreur serveur

---

## Déploiement

### Déploiement avec Docker Compose

1. **Configuration de production**
```yaml
# docker-compose.prod.yml
version: '3.8'
services:
  postgres:
    image: postgres:15
    environment:
      POSTGRES_USER: ${DB_USERNAME}
      POSTGRES_PASSWORD: ${DB_PASSWORD}
      POSTGRES_DB: ${DB_DATABASE}
    volumes:
      - postgres_data:/var/lib/postgresql/data
    networks:
      - todo-network

  backend:
    build: ./backend
    environment:
      - DB_DRIVER=postgres
      - DB_HOST=postgres
      - DB_PORT=5432
      - DB_USERNAME=${DB_USERNAME}
      - DB_PASSWORD=${DB_PASSWORD}
      - DB_DATABASE=${DB_DATABASE}
    depends_on:
      - postgres
    networks:
      - todo-network

  frontend:
    build: ./frontend
    ports:
      - "80:80"
    depends_on:
      - backend
    networks:
      - todo-network
```

2. **Lancement en production**
```bash
docker-compose -f docker-compose.prod.yml up -d
```

### Bonnes Pratiques Implémentées

#### Backend
- ✅ **Injection de Dépendances** : Services injectés dans les contrôleurs
- ✅ **Validation des Données** : Contrôles côté serveur
- ✅ **Gestion d'Erreurs** : Codes de statut HTTP appropriés
- ✅ **Logging** : Traçabilité des opérations
- ✅ **CORS** : Configuration pour les requêtes cross-origin

#### Frontend
- ✅ **Composants Réutilisables** : Architecture modulaire
- ✅ **Gestion d'État** : État local et persistance
- ✅ **Validation Côté Client** : Contrôles de saisie
- ✅ **UX/UI** : Interface intuitive et responsive
- ✅ **Performance** : Optimisations de rendu

### Tests

#### Backend Tests
```bash
cd backend
go test ./...
```

#### Frontend Tests
```bash
cd frontend
npm test
```

### Linting et Formatage

#### Backend
```bash
cd backend
go fmt ./...
go vet ./...
```

#### Frontend
```bash
cd frontend
npm run lint
```

---

## Contributions

### Comment Contribuer

1. **Fork** le projet
2. **Créer** une branche feature (`git checkout -b feature/nouvelle-fonctionnalite`)
3. **Commit** vos changements (`git commit -m 'Ajout d'une nouvelle fonctionnalité'`)
4. **Push** vers la branche (`git push origin feature/nouvelle-fonctionnalite`)
5. **Ouvrir** une Pull Request

### Standards de Code

#### Go
- Suivre les conventions Go standard
- Utiliser `gofmt` pour le formatage
- Ajouter des commentaires pour les fonctions publiques
- Écrire des tests unitaires

#### React/TypeScript
- Utiliser des composants fonctionnels
- Typer strictement avec TypeScript
- Suivre les conventions de nommage camelCase
- Utiliser des hooks personnalisés quand approprié

### Roadmap

#### Fonctionnalités Futures
- [ ] **Authentification** : Système de connexion utilisateur
- [ ] **Catégories** : Organisation des tâches par catégories
- [ ] **Échéances** : Dates de fin pour les tâches
- [ ] **Notifications** : Rappels et notifications
- [ ] **Export/Import** : Sauvegarde et restauration des données
- [ ] **API GraphQL** : Alternative à l'API REST
- [ ] **Tests E2E** : Tests d'intégration complets
- [ ] **Monitoring** : Observabilité et métriques

#### Améliorations Techniques
- [ ] **Cache Redis** : Mise en cache pour les performances
- [ ] **Rate Limiting** : Protection contre les abus
- [ ] **Logging Centralisé** : ELK Stack ou équivalent
- [ ] **CI/CD** : Pipeline de déploiement automatisé
- [ ] **Monitoring** : APM et alertes
- [ ] **Sécurité** : Audit de sécurité et bonnes pratiques

---


### Issues et Bugs
- 🐛 **Signaler un bug** : Créer une issue avec le label `bug`
- 💡 **Suggérer une fonctionnalité** : Créer une issue avec le label `enhancement`
- ❓ **Question** : Créer une issue avec le label `question`
---

*Dernière mise à jour : septembre 2025*
*Version : 1.0.0*
