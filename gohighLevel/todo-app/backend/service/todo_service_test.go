// Package service tests
package service

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	todov1 "github.com/todo-app/backend/gen/todo/v1"
)

func TestCreateTodo(t *testing.T) {
	svc := NewTodoService()
	ctx := context.Background()

	// Test creating a todo
	req := connect.NewRequest(&todov1.CreateTodoRequest{
		Title: "Test Todo",
	})

	resp, err := svc.CreateTodo(ctx, req)
	if err != nil {
		t.Fatalf("CreateTodo failed: %v", err)
	}

	if resp.Msg.Todo == nil {
		t.Fatal("Expected todo in response")
	}

	if resp.Msg.Todo.Title != "Test Todo" {
		t.Errorf("Expected title 'Test Todo', got '%s'", resp.Msg.Todo.Title)
	}

	if resp.Msg.Todo.Completed != false {
		t.Error("Expected completed to be false")
	}
}

func TestCreateTodoEmptyTitle(t *testing.T) {
	svc := NewTodoService()
	ctx := context.Background()

	req := connect.NewRequest(&todov1.CreateTodoRequest{
		Title: "",
	})

	_, err := svc.CreateTodo(ctx, req)
	if err == nil {
		t.Error("Expected error for empty title")
	}
}

func TestListTodos(t *testing.T) {
	svc := NewTodoService()
	ctx := context.Background()

	// Create some todos first
	titles := []string{"Todo 1", "Todo 2", "Todo 3"}
	for _, title := range titles {
		req := connect.NewRequest(&todov1.CreateTodoRequest{Title: title})
		_, err := svc.CreateTodo(ctx, req)
		if err != nil {
			t.Fatalf("CreateTodo failed: %v", err)
		}
	}

	// List todos
	listReq := connect.NewRequest(&todov1.ListTodosRequest{})
	resp, err := svc.ListTodos(ctx, listReq)
	if err != nil {
		t.Fatalf("ListTodos failed: %v", err)
	}

	if len(resp.Msg.Todos) != 3 {
		t.Errorf("Expected 3 todos, got %d", len(resp.Msg.Todos))
	}
}
