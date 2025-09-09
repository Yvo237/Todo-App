# 🔌 API Documentation - Todo Application

## Vue d'Ensemble

L'API Todo est une API REST construite avec Go qui fournit des endpoints pour la gestion complète des tâches. Elle suit les principes REST et utilise JSON comme format d'échange de données.

## Informations Générales

- **Base URL :** `http://localhost:8080/api`
- **Format :** JSON
- **Authentification :** Aucune (pour cette version)
- **Version :** 1.0.0

## Endpoints

### 1. Lister toutes les tâches

```http
GET /api/todos
```

**Description :** Récupère la liste de toutes les tâches.

**Paramètres :** Aucun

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
  },
  {
    "id": 2,
    "title": "Implémenter le pattern Repository",
    "description": "Créer l'interface et l'implémentation en mémoire",
    "priority": "MEDIUM",
    "completed": true,
    "createdAt": "2024-01-01T11:00:00Z",
    "updatedAt": "2024-01-01T12:00:00Z"
  }
]
```

**Codes de statut :**
- `200 OK` : Succès
- `500 Internal Server Error` : Erreur serveur

---

### 2. Créer une tâche

```http
POST /api/todos
Content-Type: application/json
```

**Description :** Crée une nouvelle tâche.

**Corps de la requête :**
```json
{
  "title": "Nouvelle tâche",
  "description": "Description optionnelle",
  "priority": "MEDIUM"
}
```

**Paramètres :**
- `title` (string, requis) : Titre de la tâche (max 100 caractères)
- `description` (string, optionnel) : Description de la tâche (max 500 caractères)
- `priority` (string, optionnel) : Priorité de la tâche (`LOW`, `MEDIUM`, `HIGH`, `URGENT`)

**Réponse :**
```json
{
  "id": 3,
  "title": "Nouvelle tâche",
  "description": "Description optionnelle",
  "priority": "MEDIUM",
  "completed": false,
  "createdAt": "2024-01-01T13:00:00Z",
  "updatedAt": "2024-01-01T13:00:00Z"
}
```

**Codes de statut :**
- `201 Created` : Tâche créée avec succès
- `400 Bad Request` : Données invalides
- `500 Internal Server Error` : Erreur serveur

**Exemples d'erreurs :**
```json
{
  "error": "le titre est obligatoire"
}
```

```json
{
  "error": "le titre ne peut pas dépasser 100 caractères"
}
```

---

### 3. Obtenir une tâche par ID

```http
GET /api/todos/{id}
```

**Description :** Récupère une tâche spécifique par son ID.

**Paramètres :**
- `id` (integer, requis) : ID de la tâche

**Réponse :**
```json
{
  "id": 1,
  "title": "Étudier l'architecture 3-tiers",
  "description": "Comprendre la séparation Repository/Service/Controller",
  "priority": "HIGH",
  "completed": false,
  "createdAt": "2024-01-01T10:00:00Z",
  "updatedAt": "2024-01-01T10:00:00Z"
}
```

**Codes de statut :**
- `200 OK` : Succès
- `400 Bad Request` : ID invalide
- `404 Not Found` : Tâche non trouvée
- `500 Internal Server Error` : Erreur serveur

---

### 4. Mettre à jour une tâche

```http
PUT /api/todos/{id}
Content-Type: application/json
```

**Description :** Met à jour une tâche existante.

**Paramètres :**
- `id` (integer, requis) : ID de la tâche

**Corps de la requête :**
```json
{
  "title": "Titre modifié",
  "description": "Description modifiée",
  "priority": "HIGH"
}
```

**Paramètres :**
- `title` (string, requis) : Nouveau titre (max 100 caractères)
- `description` (string, optionnel) : Nouvelle description (max 500 caractères)
- `priority` (string, optionnel) : Nouvelle priorité

**Réponse :**
```json
{
  "id": 1,
  "title": "Titre modifié",
  "description": "Description modifiée",
  "priority": "HIGH",
  "completed": false,
  "createdAt": "2024-01-01T10:00:00Z",
  "updatedAt": "2024-01-01T14:00:00Z"
}
```

**Codes de statut :**
- `200 OK` : Tâche mise à jour avec succès
- `400 Bad Request` : Données invalides ou ID invalide
- `404 Not Found` : Tâche non trouvée
- `500 Internal Server Error` : Erreur serveur

---

### 5. Supprimer une tâche

```http
DELETE /api/todos/{id}
```

**Description :** Supprime une tâche existante.

**Paramètres :**
- `id` (integer, requis) : ID de la tâche

**Réponse :** Aucun contenu

**Codes de statut :**
- `204 No Content` : Tâche supprimée avec succès
- `400 Bad Request` : ID invalide
- `404 Not Found` : Tâche non trouvée
- `500 Internal Server Error` : Erreur serveur

---

### 6. Marquer une tâche comme terminée

```http
PUT /api/todos/{id}/completed
```

**Description :** Marque une tâche comme terminée ou non terminée.

**Paramètres :**
- `id` (integer, requis) : ID de la tâche

**Réponse :**
```json
{
  "id": 1,
  "title": "Étudier l'architecture 3-tiers",
  "description": "Comprendre la séparation Repository/Service/Controller",
  "priority": "HIGH",
  "completed": true,
  "createdAt": "2024-01-01T10:00:00Z",
  "updatedAt": "2024-01-01T15:00:00Z"
}
```

**Codes de statut :**
- `200 OK` : Tâche mise à jour avec succès
- `400 Bad Request` : ID invalide
- `404 Not Found` : Tâche non trouvée
- `500 Internal Server Error` : Erreur serveur

---

### 7. Health Check

```http
GET /health
```

**Description :** Vérifie l'état de santé de l'API.

**Réponse :**
```json
{
  "status": "OK",
  "message": "Todo API opérationnelle - Architecture 3 tiers",
  "time": "2024-01-01T15:30:00Z",
  "architecture": "Repository -> Service -> Controller"
}
```

**Codes de statut :**
- `200 OK` : API opérationnelle

---

## Modèles de Données

### Todo

```typescript
interface Todo {
  id: number;           // Identifiant unique
  title: string;        // Titre de la tâche (max 100 caractères)
  description?: string; // Description optionnelle (max 500 caractères)
  priority: Priority;   // Priorité de la tâche
  completed: boolean;   // Statut de completion
  createdAt: string;    // Date de création (ISO 8601)
  updatedAt: string;    // Date de dernière modification (ISO 8601)
}
```

### Priority

```typescript
type Priority = "LOW" | "MEDIUM" | "HIGH" | "URGENT";
```

### TodoRequest

```typescript
interface TodoRequest {
  title: string;        // Titre de la tâche (requis)
  description?: string; // Description optionnelle
  priority?: Priority;  // Priorité optionnelle
}
```

---

## Codes de Statut HTTP

| Code | Description | Utilisation |
|------|-------------|-------------|
| `200` | OK | Requête réussie |
| `201` | Created | Ressource créée avec succès |
| `204` | No Content | Suppression réussie |
| `400` | Bad Request | Données invalides |
| `404` | Not Found | Ressource non trouvée |
| `500` | Internal Server Error | Erreur serveur |

---

## Gestion des Erreurs

### Format des Erreurs

Toutes les erreurs suivent le format standard :

```json
{
  "error": "Message d'erreur descriptif"
}
```

### Types d'Erreurs

#### Validation des Données
```json
{
  "error": "le titre est obligatoire"
}
```

```json
{
  "error": "le titre ne peut pas dépasser 100 caractères"
}
```

```json
{
  "error": "la description ne peut pas dépasser 500 caractères"
}
```

```json
{
  "error": "priorité invalide. Valeurs acceptées: LOW, MEDIUM, HIGH, URGENT"
}
```

#### Ressources Non Trouvées
```json
{
  "error": "tâche non trouvée"
}
```

#### Erreurs Serveur
```json
{
  "error": "Impossible de créer la tâche"
}
```

---

## Exemples d'Utilisation

### cURL

#### Lister toutes les tâches
```bash
curl -X GET http://localhost:8080/api/todos
```

#### Créer une tâche
```bash
curl -X POST http://localhost:8080/api/todos \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Nouvelle tâche",
    "description": "Description de la tâche",
    "priority": "HIGH"
  }'
```

#### Mettre à jour une tâche
```bash
curl -X PUT http://localhost:8080/api/todos/1 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Titre modifié",
    "description": "Description modifiée",
    "priority": "MEDIUM"
  }'
```

#### Supprimer une tâche
```bash
curl -X DELETE http://localhost:8080/api/todos/1
```

#### Marquer comme terminée
```bash
curl -X PUT http://localhost:8080/api/todos/1/completed
```

### JavaScript (Fetch)

#### Lister toutes les tâches
```javascript
const response = await fetch('http://localhost:8080/api/todos');
const todos = await response.json();
console.log(todos);
```

#### Créer une tâche
```javascript
const newTodo = {
  title: 'Nouvelle tâche',
  description: 'Description de la tâche',
  priority: 'HIGH'
};

const response = await fetch('http://localhost:8080/api/todos', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
  },
  body: JSON.stringify(newTodo)
});

const createdTodo = await response.json();
console.log(createdTodo);
```

#### Mettre à jour une tâche
```javascript
const updatedTodo = {
  title: 'Titre modifié',
  description: 'Description modifiée',
  priority: 'MEDIUM'
};

const response = await fetch('http://localhost:8080/api/todos/1', {
  method: 'PUT',
  headers: {
    'Content-Type': 'application/json',
  },
  body: JSON.stringify(updatedTodo)
});

const result = await response.json();
console.log(result);
```

#### Supprimer une tâche
```javascript
const response = await fetch('http://localhost:8080/api/todos/1', {
  method: 'DELETE'
});

if (response.ok) {
  console.log('Tâche supprimée avec succès');
}
```

#### Marquer comme terminée
```javascript
const response = await fetch('http://localhost:8080/api/todos/1/completed', {
  method: 'PUT'
});

const updatedTodo = await response.json();
console.log(updatedTodo);
```
## Rate Limiting

Actuellement, l'API ne dispose pas de rate limiting. Pour une utilisation en production, il est recommandé d'implémenter :

- **Rate limiting par IP** : Limiter le nombre de requêtes par minute
- **Rate limiting par utilisateur** : Limiter par utilisateur authentifié
- **Throttling** : Ralentir les requêtes excessives

---

## CORS (Cross-Origin Resource Sharing)

L'API est configurée pour accepter les requêtes depuis :
- `http://localhost:3000`
- `http://localhost:5173`
- `http://localhost:80`
- `http://localhost`

**Méthodes autorisées :** GET, POST, PUT, DELETE, OPTIONS
**Headers autorisés :** Tous

---

## Versioning

L'API utilise actuellement la version 1.0.0. Pour les futures versions :

- **URL Versioning :** `/api/v1/todos`, `/api/v2/todos`
- **Header Versioning :** `Accept: application/vnd.todo.v1+json`
- **Query Parameter :** `?version=1`

---

## Monitoring et Logs

### Logs Disponibles
- **Requêtes HTTP** : Méthode, URL, adresse IP
- **Erreurs** : Détails des erreurs avec stack trace
- **Opérations métier** : Création, modification, suppression de tâches

### Métriques Recommandées
- **Temps de réponse** : P50, P95, P99
- **Taux d'erreur** : Pourcentage d'erreurs 4xx/5xx
- **Débit** : Requêtes par seconde
- **Utilisation des ressources** : CPU, mémoire, base de données

---

*Cette documentation est maintenue à jour avec les évolutions de l'API.*
