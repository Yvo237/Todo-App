import { useState, useEffect } from 'react'; 
import { Plus, Trash2, Check, Clock, AlertTriangle, Zap, Circle, Edit2, Save, X, Sun, Moon, Search } from 'lucide-react';

const API_BASE_URL = import.meta.env.VITE_API_URL ? `${import.meta.env.VITE_API_URL}/api` : 'http://localhost:8080/api';

type Priority = 'LOW' | 'MEDIUM' | 'HIGH' | 'URGENT';
type FilterType = 'ALL' | 'COMPLETED' | 'PENDING';
type PriorityFilter = 'ALL' | Priority;

interface Todo {
  id: number;
  title: string;
  description?: string;
  priority: Priority;
  completed: boolean;
  createdAt: string;
  updatedAt?: string;
}

interface NewTodo {
  title: string;
  description: string;
  priority: Priority;
}

interface EditingTodo {
  id: number;
  title: string;
  description: string;
  priority: Priority;
}

// COMPOSANT PRINCIPAL TODOAPP
const TodoApp = () => {
  const [todos, setTodos] = useState<Todo[]>([]);
  const [newTodo, setNewTodo] = useState<NewTodo>({ title: '', description: '', priority: 'MEDIUM' });
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [darkMode, setDarkMode] = useState(() => {
    const saved = localStorage.getItem('darkMode');
    return saved ? JSON.parse(saved) : false;
  });
  const [filter, setFilter] = useState<FilterType>('ALL');
  const [priorityFilter, setPriorityFilter] = useState<PriorityFilter>('ALL');
  const [searchTerm, setSearchTerm] = useState('');
  const [editingTodo, setEditingTodo] = useState<EditingTodo | null>(null);

  useEffect(() => {
    fetchTodos();
  }, []);

  useEffect(() => {
    localStorage.setItem('darkMode', JSON.stringify(darkMode));
    if (darkMode) {
      document.documentElement.classList.add('dark');
    } else {
      document.documentElement.classList.remove('dark');
    }
  }, [darkMode]);

  // FONCTIONS D'INTERACTION AVEC L'API
  const fetchTodos = async () => {
    try {
      setLoading(true);
      const response = await fetch(`${API_BASE_URL}/todos`);
      if (!response.ok) throw new Error('Erreur lors du chargement');
      const data: Todo[] = await response.json();
      setTodos(data || []);
      setError('');
    } catch (err) {
      setError('Impossible de charger les tâches');
      console.error('Erreur:', err);
    } finally {
      setLoading(false);
    }
  };

  const createTodo = async () => {
    if (!newTodo.title.trim()) {
      setError('Le titre est obligatoire');
      return;
    }

    try {
      setLoading(true);
      const response = await fetch(`${API_BASE_URL}/todos`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(newTodo)
      });
      
      if (!response.ok) {
        const errorText = await response.text();
        throw new Error(errorText);
      }
      
      const createdTodo: Todo = await response.json();
      setTodos([...todos, createdTodo]);
      setNewTodo({ title: '', description: '', priority: 'MEDIUM' });
      setError('');
    } catch (err: any) {
      setError(err.message || 'Erreur lors de la création');
    } finally {
      setLoading(false);
    }
  };

  const updateTodo = async (id: number, updatedData: Partial<NewTodo>) => {
    try {
      setLoading(true);
      const response = await fetch(`${API_BASE_URL}/todos/${id}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(updatedData)
      });
      
      if (!response.ok) throw new Error('Erreur lors de la mise à jour');
      
      const updatedTodo: Todo = await response.json();
      setTodos(todos.map(todo => todo.id === id ? updatedTodo : todo));
      setEditingTodo(null);
      setError('');
    } catch (err) {
      setError('Impossible de mettre à jour la tâche');
    } finally {
      setLoading(false);
    }
  };

  const deleteTodo = async (id: number) => {
    try {
      setLoading(true);
      const response = await fetch(`${API_BASE_URL}/todos/${id}`, {
        method: 'DELETE'
      });
      
      if (!response.ok) throw new Error('Erreur lors de la suppression');
      
      setTodos(todos.filter(todo => todo.id !== id));
      setError('');
    } catch (err) {
      setError('Impossible de supprimer la tâche');
    } finally {
      setLoading(false);
    }
  };

  const toggleCompleted = async (id: number) => {
    try {
      setLoading(true);
      const response = await fetch(`${API_BASE_URL}/todos/${id}/completed`, {
        method: 'PUT'
      });
      
      if (!response.ok) throw new Error('Erreur lors de la mise à jour');
      
      const updatedTodo: Todo = await response.json();
      setTodos(todos.map(todo => todo.id === id ? updatedTodo : todo));
      setError('');
    } catch (err) {
      setError('Impossible de mettre à jour la tâche');
    } finally {
      setLoading(false);
    }
  };

    // FONCTIONS DE GESTION DE L'ÉDITION
  const startEditing = (todo: Todo) => {
    setEditingTodo({
      id: todo.id,
      title: todo.title,
      description: todo.description || '',
      priority: todo.priority
    });
  };

  const cancelEditing = () => {
    setEditingTodo(null);
  };

  const saveEditing = () => {
    if (editingTodo && editingTodo.title.trim()) {
      updateTodo(editingTodo.id, {
        title: editingTodo.title,
        description: editingTodo.description,
        priority: editingTodo.priority
      });
    }
  };

  // fonction utilitaires pour l'affichage
  const getPriorityIcon = (priority: Priority) => {
    switch (priority) {
      case 'LOW': return <Circle className="w-4 h-4 text-green-500" />;
      case 'MEDIUM': return <Clock className="w-4 h-4 text-blue-500" />;
      case 'HIGH': return <AlertTriangle className="w-4 h-4 text-orange-500" />;
      case 'URGENT': return <Zap className="w-4 h-4 text-red-500" />;
      default: return <Circle className="w-4 h-4 text-gray-400" />;
    }
  };

  const getPriorityColor = (priority: Priority) => {
    switch (priority) {
      case 'LOW': return 'bg-green-50 dark:bg-green-900/20 border-green-200 dark:border-green-800';
      case 'MEDIUM': return 'bg-blue-50 dark:bg-blue-900/20 border-blue-200 dark:border-blue-800';
      case 'HIGH': return 'bg-orange-50 dark:bg-orange-900/20 border-orange-200 dark:border-orange-800';
      case 'URGENT': return 'bg-red-50 dark:bg-red-900/20 border-red-200 dark:border-red-800';
      default: return 'bg-gray-50 dark:bg-gray-800 border-gray-200 dark:border-gray-700';
    }
  };

  const getPriorityBadgeColor = (priority: Priority) => {
    switch (priority) {
      case 'URGENT': return 'bg-red-100 dark:bg-red-900/30 text-red-700 dark:text-red-300';
      case 'HIGH': return 'bg-orange-100 dark:bg-orange-900/30 text-orange-700 dark:text-orange-300';
      case 'MEDIUM': return 'bg-blue-100 dark:bg-blue-900/30 text-blue-700 dark:text-blue-300';
      case 'LOW': return 'bg-green-100 dark:bg-green-900/30 text-green-700 dark:text-green-300';
      default: return 'bg-gray-100 dark:bg-gray-700 text-gray-700 dark:text-gray-300';
    }
  };

  // Filtrage des tâches
  const filteredTodos = todos.filter(todo => {
    const matchesFilter = filter === 'ALL' || 
      (filter === 'COMPLETED' && todo.completed) || 
      (filter === 'PENDING' && !todo.completed);
    
    const matchesPriority = priorityFilter === 'ALL' || todo.priority === priorityFilter;
    
    const matchesSearch = searchTerm === '' || 
      todo.title.toLowerCase().includes(searchTerm.toLowerCase()) ||
      (todo.description && todo.description.toLowerCase().includes(searchTerm.toLowerCase()));
    
    return matchesFilter && matchesPriority && matchesSearch;
  });

  // CALCULS DES STATISTIQUES
  const completedCount = todos.filter(t => t.completed).length;
  const pendingCount = todos.filter(t => !t.completed).length;
  const urgentCount = todos.filter(t => t.priority === 'URGENT' && !t.completed).length;

  return (
    <div className={`min-h-screen transition-colors duration-300 ${
      darkMode 
        ? 'bg-gradient-to-br from-gray-900 via-gray-800 to-gray-900' 
        : 'bg-gradient-to-br from-indigo-50 via-white to-cyan-50'
    }`}>
      <div className="container mx-auto px-4 py-8 max-w-6xl">
        {/* En-tête avec toggle dark mode */}
        <div className="flex justify-between items-center mb-8">
          <div className="text-center flex-1">
            <h1 className="text-4xl font-bold text-gray-800 dark:text-white mb-2">
              📋 Todo List
            </h1>
            <p className="text-gray-600 dark:text-gray-300">Gérez vos tâches efficacement</p>
          </div>
          <button
            onClick={() => setDarkMode(!darkMode)}
            className="p-3 rounded-lg bg-white dark:bg-gray-800 shadow-lg border border-gray-200 dark:border-gray-700 hover:shadow-xl transition-all duration-200"
            title={darkMode ? 'Mode clair' : 'Mode sombre'}
          >
            {darkMode ? <Sun className="w-6 h-6 text-yellow-500" /> : <Moon className="w-6 h-6 text-gray-600" />}
          </button>
        </div>

        {/* Formulaire d'ajout */}
        <div className="bg-white dark:bg-gray-800 rounded-xl shadow-lg border border-gray-200 dark:border-gray-700 transition-colors duration-300 p-6 mb-8">
          <h2 className="text-xl font-semibold text-gray-700 dark:text-gray-200 mb-4">Ajouter une nouvelle tâche</h2>
          
          <div className="space-y-4">
            <div>
              <input
                type="text"
                placeholder="Titre de la tâche *"
                className="w-full px-4 py-3 border border-gray-300 dark:border-gray-600 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent transition duration-200 bg-white dark:bg-gray-700 text-gray-900 dark:text-gray-100 placeholder-gray-500 dark:placeholder-gray-400"
                value={newTodo.title}
                onChange={(e) => setNewTodo({...newTodo, title: e.target.value})}
              />
            </div>
            
            <div>
              <textarea
                placeholder="Description (optionnelle)"
                className="w-full px-4 py-3 border border-gray-300 dark:border-gray-600 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent transition duration-200 bg-white dark:bg-gray-700 text-gray-900 dark:text-gray-100 placeholder-gray-500 dark:placeholder-gray-400"
                rows={3}
                value={newTodo.description}
                onChange={(e) => setNewTodo({...newTodo, description: e.target.value})}
              />
            </div>
            
            <div className="flex flex-col sm:flex-row gap-4">
              <select
                className="w-full px-4 py-3 border border-gray-300 dark:border-gray-600 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent transition duration-200 bg-white dark:bg-gray-700 text-gray-900 dark:text-gray-100 placeholder-gray-500 dark:placeholder-gray-400 flex-1"
                value={newTodo.priority}
                onChange={(e) => setNewTodo({...newTodo, priority: e.target.value as Priority})}
              >
                <option value="LOW">🟢 Faible</option>
                <option value="MEDIUM">🔵 Moyenne</option>
                <option value="HIGH">🟠 Élevée</option>
                <option value="URGENT">🔴 Urgente</option>
              </select>
              
              <button
                onClick={createTodo}
                disabled={loading || !newTodo.title.trim()}
                className="bg-blue-600 hover:bg-blue-700 text-white font-medium px-6 py-3 rounded-lg transition-colors duration-200 disabled:opacity-50 disabled:cursor-not-allowed flex items-center gap-2"
              >
                <Plus className="w-4 h-4" />
                Ajouter
              </button>
            </div>
          </div>
        </div>

        {/* Filtres et recherche */}
        <div className="bg-white dark:bg-gray-800 rounded-xl shadow-lg border border-gray-200 dark:border-gray-700 transition-colors duration-300 p-6 mb-8">
          <div className="flex flex-col lg:flex-row gap-4">
            {/* Recherche */}
            <div className="flex-1">
              <div className="relative">
                <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 w-4 h-4 text-gray-400" />
                <input
                  type="text"
                  placeholder="Rechercher dans les tâches..."
                  className="w-full px-4 py-3 border border-gray-300 dark:border-gray-600 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent transition duration-200 bg-white dark:bg-gray-700 text-gray-900 dark:text-gray-100 placeholder-gray-500 dark:placeholder-gray-400 pl-10"
                  value={searchTerm}
                  onChange={(e) => setSearchTerm(e.target.value)}
                />
              </div>
            </div>

            {/* Filtres */}
            <div className="flex flex-wrap gap-2">
              <select
                className="w-full px-4 py-3 border border-gray-300 dark:border-gray-600 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent transition duration-200 bg-white dark:bg-gray-700 text-gray-900 dark:text-gray-100 placeholder-gray-500 dark:placeholder-gray-400 w-auto"
                value={filter}
                onChange={(e) => setFilter(e.target.value as FilterType)}
              >
                <option value="ALL">Toutes</option>
                <option value="PENDING">En cours</option>
                <option value="COMPLETED">Terminées</option>
              </select>

              <select
                className="w-full px-4 py-3 border border-gray-300 dark:border-gray-600 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent transition duration-200 bg-white dark:bg-gray-700 text-gray-900 dark:text-gray-100 placeholder-gray-500 dark:placeholder-gray-400 w-auto"
                value={priorityFilter}
                onChange={(e) => setPriorityFilter(e.target.value as PriorityFilter)}
              >
                <option value="ALL">Toutes priorités</option>
                <option value="LOW">Faible</option>
                <option value="MEDIUM">Moyenne</option>
                <option value="HIGH">Élevée</option>
                <option value="URGENT">Urgente</option>
              </select>
            </div>
          </div>
        </div>

        {/* Messages d'erreur */}
        {error && (
          <div className="bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-800 text-red-700 dark:text-red-300 px-4 py-3 rounded-lg mb-6">
            {error}
          </div>
        )}

        {/* Indicateur de chargement */}
        {loading && (
          <div className="text-center mb-6">
                          <div className="inline-flex items-center gap-2 text-gray-600 dark:text-gray-300">
                <div className="animate-spin rounded-full h-4 w-4 border-b-2 border-blue-600"></div>
                Chargement...
              </div>
          </div>
        )}

        {/* Statistiques */}
        <div className="grid grid-cols-2 sm:grid-cols-4 gap-4 mb-8">
          <div className="bg-white dark:bg-gray-800 rounded-xl shadow-lg border border-gray-200 dark:border-gray-700 transition-colors duration-300 p-4 text-center">
            <div className="text-2xl font-bold text-gray-700 dark:text-gray-200">{todos.length}</div>
            <div className="text-sm text-gray-500 dark:text-gray-400">Total</div>
          </div>
          <div className="bg-white dark:bg-gray-800 rounded-xl shadow-lg border border-gray-200 dark:border-gray-700 transition-colors duration-300 p-4 text-center">
            <div className="text-2xl font-bold text-green-600 dark:text-green-400">{completedCount}</div>
            <div className="text-sm text-gray-500 dark:text-gray-400">Terminées</div>
          </div>
          <div className="bg-white dark:bg-gray-800 rounded-xl shadow-lg border border-gray-200 dark:border-gray-700 transition-colors duration-300 p-4 text-center">
            <div className="text-2xl font-bold text-orange-600 dark:text-orange-400">{pendingCount}</div>
            <div className="text-sm text-gray-500 dark:text-gray-400">En cours</div>
          </div>
          <div className="bg-white dark:bg-gray-800 rounded-xl shadow-lg border border-gray-200 dark:border-gray-700 transition-colors duration-300 p-4 text-center">
            <div className="text-2xl font-bold text-red-600 dark:text-red-400">{urgentCount}</div>
            <div className="text-sm text-gray-500 dark:text-gray-400">Urgentes</div>
          </div>
        </div>

        {/* Instructions d'utilisation */}
        {todos.length > 0 && (
          <div className="bg-blue-50 dark:bg-blue-900/20 border border-blue-200 dark:border-blue-800 rounded-lg p-4 mb-6">
            <div className="flex items-center gap-2 text-blue-700 dark:text-blue-300">
              <div className="w-6 h-6 rounded-full border-2 border-blue-400 flex items-center justify-center">
                <div className="w-2 h-2 rounded-full bg-blue-400"></div>
              </div>
              <span className="text-sm font-medium">💡 Cliquez sur le cercle à gauche de chaque tâche pour la marquer comme terminée</span>
            </div>
          </div>
        )}

        {/* Liste des tâches */}
        <div className="space-y-4">
          {filteredTodos.length === 0 ? (
            <div className="text-center py-12 bg-white dark:bg-gray-800 rounded-xl shadow-lg border border-gray-200 dark:border-gray-700 transition-colors duration-300">
              <div className="text-6xl mb-4">📝</div>
              <h3 className="text-xl font-medium text-gray-600 dark:text-gray-300 mb-2">
                {searchTerm || filter !== 'ALL' || priorityFilter !== 'ALL' ? 'Aucune tâche trouvée' : 'Aucune tâche'}
              </h3>
              <p className="text-gray-500 dark:text-gray-400">
                {searchTerm || filter !== 'ALL' || priorityFilter !== 'ALL' 
                  ? 'Essayez de modifier vos filtres' 
                  : 'Ajoutez votre première tâche pour commencer !'
                }
              </p>
            </div>
          ) : (
            filteredTodos.map((todo) => (
              <div
                key={todo.id}
                className={`p-6 rounded-xl border-2 transition-all duration-200 hover:shadow-lg ${
                  todo.completed 
                    ? 'bg-gray-50 dark:bg-gray-800 border-gray-300 dark:border-gray-600 opacity-75' 
                    : `${getPriorityColor(todo.priority)} hover:shadow-md`
                }`}
              >
                <div className="flex items-start gap-4">
                  {/* Bouton de statut - Plus visible */}
                  <button
                    onClick={() => toggleCompleted(todo.id)}
                    className={`mt-1 w-8 h-8 rounded-full border-2 flex items-center justify-center transition duration-200 hover:scale-110 ${
                      todo.completed 
                        ? 'bg-green-500 border-green-500 text-white shadow-lg' 
                        : 'border-gray-300 dark:border-gray-600 hover:border-green-400 hover:bg-green-50 dark:hover:bg-green-900/20'
                    }`}
                    title={todo.completed ? 'Marquer comme non terminée' : 'Marquer comme terminée'}
                  >
                    {todo.completed ? (
                      <Check className="w-4 h-4" />
                    ) : (
                      <div className="w-2 h-2 rounded-full bg-gray-400 dark:bg-gray-500"></div>
                    )}
                  </button>

                  {/* Contenu de la tâche */}
                  <div className="flex-1 min-w-0">
                    {editingTodo && editingTodo.id === todo.id ? (
                      // Mode édition
                      <div className="space-y-3">
                        <input
                          type="text"
                          className="w-full px-4 py-3 border border-gray-300 dark:border-gray-600 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent transition duration-200 bg-white dark:bg-gray-700 text-gray-900 dark:text-gray-100 placeholder-gray-500 dark:placeholder-gray-400 text-lg font-medium"
                          value={editingTodo.title}
                          onChange={(e) => setEditingTodo({...editingTodo, title: e.target.value})}
                        />
                        <textarea
                          className="w-full px-4 py-3 border border-gray-300 dark:border-gray-600 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent transition duration-200 bg-white dark:bg-gray-700 text-gray-900 dark:text-gray-100 placeholder-gray-500 dark:placeholder-gray-400"
                          rows={2}
                          value={editingTodo.description}
                          onChange={(e) => setEditingTodo({...editingTodo, description: e.target.value})}
                        />
                        <div className="flex gap-2">
                          <select
                            className="w-full px-4 py-3 border border-gray-300 dark:border-gray-600 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent transition duration-200 bg-white dark:bg-gray-700 text-gray-900 dark:text-gray-100 placeholder-gray-500 dark:placeholder-gray-400 w-auto"
                            value={editingTodo.priority}
                            onChange={(e) => setEditingTodo({...editingTodo, priority: e.target.value as Priority})}
                          >
                            <option value="LOW">🟢 Faible</option>
                            <option value="MEDIUM">🔵 Moyenne</option>
                            <option value="HIGH">🟠 Élevée</option>
                            <option value="URGENT">🔴 Urgente</option>
                          </select>
                          <button
                            onClick={saveEditing}
                            className="bg-blue-600 hover:bg-blue-700 text-white font-medium px-3 py-1 rounded-lg transition-colors duration-200 disabled:opacity-50 disabled:cursor-not-allowed flex items-center gap-1"
                          >
                            <Save className="w-4 h-4" />
                            Sauver
                          </button>
                          <button
                            onClick={cancelEditing}
                            className="bg-gray-200 hover:bg-gray-300 dark:bg-gray-700 dark:hover:bg-gray-600 text-gray-800 dark:text-gray-200 font-medium px-3 py-1 rounded-lg transition-colors duration-200 flex items-center gap-1"
                          >
                            <X className="w-4 h-4" />
                            Annuler
                          </button>
                        </div>
                      </div>
                    ) : (
                      // Mode affichage
                      <>
                        <div className="flex items-center gap-2 mb-2">
                          {getPriorityIcon(todo.priority)}
                          <h3 className={`text-lg font-medium ${
                            todo.completed ? 'line-through text-gray-500 dark:text-gray-400' : 'text-gray-800 dark:text-gray-200'
                          }`}>
                            {todo.title}
                          </h3>
                        </div>
                        
                        {todo.description && (
                          <p className={`text-sm mb-3 ${
                            todo.completed ? 'text-gray-400 dark:text-gray-500' : 'text-gray-600 dark:text-gray-300'
                          }`}>
                            {todo.description}
                          </p>
                        )}
                        
                        <div className="flex items-center gap-4 text-xs text-gray-500 dark:text-gray-400">
                          <span>Créée: {new Date(todo.createdAt).toLocaleDateString('fr-FR')}</span>
                          <span className={`px-2 py-1 rounded-full text-xs font-medium ${getPriorityBadgeColor(todo.priority)}`}>
                            {todo.priority}
                          </span>
                        </div>
                      </>
                    )}
                  </div>

                  {/* Boutons d'action */}
                  {!(editingTodo && editingTodo.id === todo.id) && (
                    <div className="flex gap-2">
                      <button
                        onClick={() => startEditing(todo)}
                        className="text-blue-500 hover:text-blue-700 hover:bg-blue-50 dark:hover:bg-blue-900/20 p-2 rounded-lg transition duration-200"
                        title="Modifier"
                      >
                        <Edit2 className="w-5 h-5" />
                      </button>
                      <button
                        onClick={() => deleteTodo(todo.id)}
                        className="text-red-500 hover:text-red-700 hover:bg-red-50 dark:hover:bg-red-900/20 p-2 rounded-lg transition duration-200"
                        title="Supprimer"
                      >
                        <Trash2 className="w-5 h-5" />
                      </button>
                    </div>
                  )}
                </div>
              </div>
            ))
          )}
        </div>

        {/* Footer */}
        <div className="mt-12 text-center text-gray-500 dark:text-gray-400 text-sm">
          <p>Application Todo développée avec Go et React</p>
          <p>Architecture basée sur les diagrammes UML (Repository, Service, Controller)</p>
        </div>
      </div>
    </div>
  );
};

export default TodoApp;