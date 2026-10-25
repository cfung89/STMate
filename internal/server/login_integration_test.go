package server_test

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/model"
	"github.com/cfung89/stmate/internal/server"
	"github.com/google/uuid"
)

func newLoginServer(t *testing.T) (*db.UserStore, *httptest.Server) {
	t.Helper()

	users, err := db.NewUserStore(filepath.Join(t.TempDir(), "users.json"))
	if err != nil {
		t.Fatal(err)
	}
	sessions, err := db.NewSessionStore(filepath.Join(dir, "sessions.json"))
	if err != nil {
		os.RemoveAll(dir)
		return err
	}
	testServer := httptest.NewServer(server.New(users, sessions))
	t.Cleanup(testServer.Close)

	return users, testServer
}

func loginRequest(t *testing.T, testServer *httptest.Server, method, path, body string) (*http.Response, []byte) {
	t.Helper()

	req, err := http.NewRequest(method, testServer.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	response, err := testServer.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()

	data, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}

	return response, data
}

func registerLoginUser(t *testing.T, testServer *httptest.Server, name, email, password string) model.User {
	t.Helper()

	payload, err := json.Marshal(map[string]string{
		"name":     name,
		"email":    email,
		"password": password,
	})
	if err != nil {
		t.Fatal(err)
	}

	response, body := loginRequest(t, testServer, http.MethodPost, "/register", string(payload))
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("Failed to create login fixture: expected 201, got %d: %s", response.StatusCode, body)
	}

	var result struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatal(err)
	}
	id, err := uuid.Parse(result.ID)
	if err != nil {
		t.Fatalf("Invalid registered user ID: %v", err)
	}
	return model.User{ID: id, Name: name, Email: email}
}

func TestLoginSucceeds(t *testing.T) {
	users, testServer := newLoginServer(t)
	const name = "Haze"
	const email = "haze@osic.net"
	const password = "iLoveRem123"
	registered := registerLoginUser(t, testServer, name, email, password)
	storedUser, ok := users.GetByID(registered.ID)
	if !ok {
		t.Fatal("Registered login fixture is missing")
	}

	response, body := loginRequest(t, testServer, http.MethodPost, "/login",
		`{"email":"`+email+`","password":"`+password+`"}`)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("Expected 200, got %d: %s", response.StatusCode, body)
	}
	if response.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("Expected JSON response, got %q", response.Header.Get("Content-Type"))
	}

	var result map[string]string
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatal(err)
	}
	if len(result) != 3 || result["message"] == "" {
		t.Fatalf("Unexpected login response fields or message: %s", body)
	}

	token := result["token"]
	if !strings.HasPrefix(token, "metro_session_") || len(strings.TrimPrefix(token, "metro_session_")) != 64 {
		t.Fatalf("Expected a session token, got %q", token)
	}
	tokenBytes, err := hex.DecodeString(strings.TrimPrefix(token, "metro_session_"))
	if err != nil || len(tokenBytes) != 32 {
		t.Fatalf("Session token does not contain 32 bytes of hexadecimal data: %q", token)
	}

	expiryValue, _, _ := strings.Cut(result["expiry"], " m=")
	expiry, err := time.Parse("2006-01-02 15:04:05.999999 -0700 MST", expiryValue)
	if err != nil {
		t.Fatalf("Invalid session expiry %q: %v", result["expiry"], err)
	}
	remaining := time.Until(expiry)
	if remaining < 59*time.Minute || remaining > 61*time.Minute {
		t.Fatalf("Expected session expiry about 60 minutes from now, got %s", remaining)
	}

	currentUser, ok := users.GetByID(registered.ID)
	if !ok || !reflect.DeepEqual(currentUser, storedUser) {
		t.Fatal("Successful login changed the registered user")
	}
}

func TestLoginRejectsInvalidCredentials(t *testing.T) {
	users, testServer := newLoginServer(t)
	const email = "haze@osic.net"
	const password = "iLoveRem123"
	registered := registerLoginUser(t, testServer, "Haze", email, password)
	original, ok := users.GetByID(registered.ID)
	if !ok {
		t.Fatal("Registered login fixture is missing")
	}

	cases := []struct {
		name string
		body string
	}{
		{
			"unregistered email",
			`{"email":"unknown@example.net","password":"iLoveRem123"}`,
		},
		{
			"incorrect password",
			`{"email":"haze@osic.net","password":"wrongPass123"}`,
		},
		{
			"empty email",
			`{"email":"","password":"iLoveRem123"}`,
		},
		{
			"empty password",
			`{"email":"haze@osic.net","password":""}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			response, body := loginRequest(t, testServer, http.MethodPost, "/login", tc.body)
			if response.StatusCode != http.StatusBadRequest {
				t.Fatalf("Expected 400, got %d: %s", response.StatusCode, body)
			}
			if response.Header.Get("Content-Type") != "application/json" {
				t.Fatalf("Expected JSON error response, got %q", response.Header.Get("Content-Type"))
			}

			var result map[string]string
			if err := json.Unmarshal(body, &result); err != nil {
				t.Fatal(err)
			}
			if len(result) != 1 || result["message"] == "" {
				t.Errorf("Expected only a non-empty error message, got %s", body)
			}

			current, ok := users.GetByID(registered.ID)
			if !ok || !reflect.DeepEqual(current, original) {
				t.Error("Rejected login changed the registered user")
			}
		})
	}
}

func TestLoginRejectsInvalidJSON(t *testing.T) {
	_, testServer := newLoginServer(t)
	cases := []struct {
		name string
		body string
	}{
		{"empty body", ""},
		{"malformed JSON", `{"email":}`},
		{"unknown field", `{"email":"user@example.net","password":"Abcdefg1","extra":true}`},
		{"multiple JSON values", `{"email":"user@example.net","password":"Abcdefg1"} {}`},
		{"oversized body", `{"email":"user@example.net","password":"Abcdefg1","padding":"` + strings.Repeat("a", 4096) + `"}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			response, body := loginRequest(t, testServer, http.MethodPost, "/login", tc.body)
			if response.StatusCode != http.StatusBadRequest {
				t.Errorf("Expected 400, got %d: %s", response.StatusCode, body)
			}
			var result map[string]string
			if err := json.Unmarshal(body, &result); err != nil {
				t.Fatal(err)
			}
			if len(result) != 1 || result["message"] != "Invalid login JSON." {
				t.Errorf("Expected only the invalid-login-JSON error, got %s", body)
			}
		})
	}
}

func TestLoginUnsupportedMethods(t *testing.T) {
	_, testServer := newLoginServer(t)
	for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions} {
		t.Run(method, func(t *testing.T) {
			response, body := loginRequest(t, testServer, method, "/login", `{"email":"user@example.net","password":"Abcdefg1"}`)
			if response.StatusCode != http.StatusMethodNotAllowed || response.Header.Get("Allow") != "POST" {
				t.Errorf("Expected 405 with Allow: POST, got %d with Allow: %q", response.StatusCode, response.Header.Get("Allow"))
			}
			if method == http.MethodHead {
				if len(body) != 0 {
					t.Error("HEAD response must have no body")
				}
			} else if !bytes.Equal(body, []byte("Method Not Allowed\n")) {
				t.Errorf("Unexpected method error response: %q", body)
			}
		})
	}
}
