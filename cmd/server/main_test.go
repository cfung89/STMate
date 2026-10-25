package main

import (
	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/server"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServer(t *testing.T) {
	// Create temp db
	users, err := db.NewUserStore(t.TempDir() + "/users.json")
	sessions, err := db.NewSessionStore(t.TempDir() + "/sessions.json")
	if err != nil {
		t.Fatal(err)
	}

	// Initialize server
	handler := server.New(users, sessions)

	// Send a test request (new user)
	req := httptest.NewRequest(
		http.MethodPost,
		"/register",
		strings.NewReader(`{"name":"Test","email":"test@example.com","password":"Abcdefg123!"}`),
	)

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusCreated {
		t.Errorf("Expected 201, got %d", recorder.Code)
	}
}
