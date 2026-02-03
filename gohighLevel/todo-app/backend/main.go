// Package main is the entry point for the Todo backend service
// This file sets up the HTTP server with ConnectRPC handlers
package main

import (
	"log"
	"net/http"
	"os"

	"connectrpc.com/connect"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"

	"github.com/todo-app/backend/gen/todo/v1/todov1connect"
	"github.com/todo-app/backend/service"
)

func main() {
	// Get port from environment or default to 8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Create our TodoService implementation
	todoService := service.NewTodoService()

	// Create the ConnectRPC handler
	// The path is automatically derived from the proto service definition
	path, handler := todov1connect.NewTodoServiceHandler(
		todoService,
		// Add interceptors here if needed (logging, auth, etc.)
		connect.WithInterceptors(),
	)

	// Create HTTP mux and register the handler
	mux := http.NewServeMux()
	mux.Handle(path, handler)

	// Add CORS middleware for frontend access
	corsHandler := corsMiddleware(mux)

	// Use h2c for HTTP/2 without TLS (required for ConnectRPC in dev)
	// h2c = HTTP/2 cleartext
	server := &http.Server{
		Addr:    ":" + port,
		Handler: h2c.NewHandler(corsHandler, &http2.Server{}),
	}

	log.Printf("🚀 Todo backend starting on port %s", port)
	log.Printf("📍 ConnectRPC endpoint: http://localhost:%s%s", port, path)

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// corsMiddleware adds CORS headers for cross-origin requests
// This allows the frontend (different origin) to call the backend
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Allow requests from any origin (for development)
		// In production, you'd restrict this to specific origins
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Connect-Protocol-Version")
		w.Header().Set("Access-Control-Expose-Headers", "Connect-Protocol-Version")

		// Handle preflight OPTIONS request
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
