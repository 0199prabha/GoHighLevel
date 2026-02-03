<!--
  App.vue - Main application component
  
  This is the root component of our Todo app.
  It contains:
  - A form to add new todos
  - A list displaying all todos
  - Status messages for user feedback
-->
<template>
  <div class="app">
    <h1>📝 Todo App</h1>
    <p class="subtitle">Interview Demo - ConnectRPC + Vue + Kubernetes</p>

    <!-- Error display -->
    <div v-if="error" class="error">
      ❌ {{ error }}
    </div>

    <!-- Add Todo Form -->
    <div class="form">
      <input
        v-model="newTodoTitle"
        type="text"
        placeholder="Enter a new todo..."
        @keyup.enter="createTodo"
      />
      <button @click="createTodo" :disabled="loading">
        {{ loading ? 'Adding...' : 'Add Todo' }}
      </button>
    </div>

    <!-- Todo List -->
    <div class="todos">
      <h2>Your Todos ({{ todos.length }})</h2>
      
      <div v-if="todos.length === 0" class="empty">
        No todos yet. Add one above!
      </div>
      
      <ul v-else>
        <li v-for="todo in todos" :key="todo.id" class="todo-item">
          <span class="todo-id">{{ todo.id }}</span>
          <span class="todo-title">{{ todo.title }}</span>
          <span class="todo-status">{{ todo.completed ? '✅' : '⏳' }}</span>
        </li>
      </ul>
    </div>

    <!-- Connection Status -->
    <div class="status">
      Backend: <code>{{ backendUrl }}</code>
    </div>
  </div>
</template>

<script>
import { todoClient } from './client.js';

export default {
  name: 'App',
  
  data() {
    return {
      // Input field for new todo
      newTodoTitle: '',
      // List of all todos
      todos: [],
      // Loading state for button
      loading: false,
      // Error message display
      error: null,
      // Backend URL for status display
      backendUrl: import.meta.env.VITE_BACKEND_URL || 'http://localhost:8080',
    };
  },

  // Fetch todos when component mounts
  mounted() {
    this.fetchTodos();
  },

  methods: {
    // Fetch all todos from backend
    async fetchTodos() {
      try {
        this.error = null;
        // Call the ListTodos RPC
        const response = await todoClient.listTodos({});
        this.todos = response.todos || [];
      } catch (err) {
        console.error('Failed to fetch todos:', err);
        this.error = `Failed to fetch todos: ${err.message}`;
      }
    },

    // Create a new todo
    async createTodo() {
      // Validate input
      if (!this.newTodoTitle.trim()) {
        this.error = 'Please enter a todo title';
        return;
      }

      this.loading = true;
      this.error = null;

      try {
        // Call the CreateTodo RPC
        const response = await todoClient.createTodo({
          title: this.newTodoTitle.trim(),
        });

        // Add the new todo to our list
        if (response.todo) {
          this.todos.push(response.todo);
        }

        // Clear the input
        this.newTodoTitle = '';
      } catch (err) {
        console.error('Failed to create todo:', err);
        this.error = `Failed to create todo: ${err.message}`;
      } finally {
        this.loading = false;
      }
    },
  },
};
</script>

<style>
/* Simple, minimal styling for interview demo */
.app {
  max-width: 600px;
  margin: 40px auto;
  padding: 20px;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
}

h1 {
  margin-bottom: 5px;
  color: #333;
}

.subtitle {
  color: #666;
  font-size: 14px;
  margin-bottom: 30px;
}

.error {
  background: #fee;
  border: 1px solid #fcc;
  color: #c00;
  padding: 10px;
  border-radius: 4px;
  margin-bottom: 20px;
}

.form {
  display: flex;
  gap: 10px;
  margin-bottom: 30px;
}

input {
  flex: 1;
  padding: 12px;
  font-size: 16px;
  border: 2px solid #ddd;
  border-radius: 4px;
}

input:focus {
  outline: none;
  border-color: #4a9eff;
}

button {
  padding: 12px 24px;
  font-size: 16px;
  background: #4a9eff;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
}

button:hover:not(:disabled) {
  background: #3d8ce0;
}

button:disabled {
  background: #ccc;
  cursor: not-allowed;
}

.todos h2 {
  font-size: 18px;
  color: #333;
  margin-bottom: 15px;
}

.empty {
  color: #999;
  font-style: italic;
}

ul {
  list-style: none;
  padding: 0;
}

.todo-item {
  display: flex;
  align-items: center;
  padding: 12px;
  background: #f9f9f9;
  border-radius: 4px;
  margin-bottom: 8px;
}

.todo-id {
  font-family: monospace;
  font-size: 12px;
  color: #999;
  margin-right: 12px;
}

.todo-title {
  flex: 1;
}

.todo-status {
  font-size: 18px;
}

.status {
  margin-top: 40px;
  padding-top: 20px;
  border-top: 1px solid #eee;
  font-size: 12px;
  color: #999;
}

code {
  background: #f0f0f0;
  padding: 2px 6px;
  border-radius: 3px;
}
</style>
