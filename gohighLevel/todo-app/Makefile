# Makefile - Common operations for the Todo App
# Usage: make <target>

.PHONY: help setup build deploy logs clean

# Default target
help:
	@echo "Todo App - Available commands:"
	@echo "  make setup    - Complete setup (build + deploy)"
	@echo "  make build    - Build Docker images"
	@echo "  make deploy   - Deploy to Kubernetes"
	@echo "  make logs     - View all logs"
	@echo "  make clean    - Remove from Kubernetes"
	@echo "  make status   - Show pod/service status"
	@echo "  make forward  - Port-forward backend"

# Complete setup
setup:
	./setup.sh

# Build images only
build:
	docker build -t todo-backend:latest ./backend
	docker build -t todo-frontend:latest ./frontend

# Deploy to K8s only
deploy:
	kubectl apply -f k8s/
	kubectl rollout status deployment/todo-backend
	kubectl rollout status deployment/todo-frontend

# View logs
logs:
	@echo "=== Backend Logs ===" 
	kubectl logs -l app=todo-backend --tail=50
	@echo ""
	@echo "=== Frontend Logs ==="
	kubectl logs -l app=todo-frontend --tail=50

# Show status
status:
	@echo "=== Pods ==="
	kubectl get pods -l 'app in (todo-backend, todo-frontend)'
	@echo ""
	@echo "=== Services ==="
	kubectl get svc -l 'app in (todo-backend, todo-frontend)'

# Port forward backend
forward:
	@echo "Backend available at http://localhost:8080"
	kubectl port-forward svc/todo-backend 8080:8080

# Cleanup
clean:
	kubectl delete -f k8s/ --ignore-not-found

# Generate protobuf (requires buf installed)
generate:
	buf generate

# Run backend locally (for development)
run-backend:
	cd backend && go run .

# Run frontend locally (for development)
run-frontend:
	cd frontend && npm install && npm run dev
