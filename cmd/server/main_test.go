package main

import (
    "net/http"
    "net/http/httptest"
    "testing"
	"strings"
    "github.com/cfung89/stmate/internal/db"
    "github.com/cfung89/stmate/internal/server"
)

func TestServer(t *testing.T) {
    // Create temp db
    users, err := db.NewUserStore(t.TempDir() + "/users.json")
    if err != nil {
        t.Fatal(err)
    }

    // Initialize server
    handler := server.New(users)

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