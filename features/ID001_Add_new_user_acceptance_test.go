package features

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/server"
	"github.com/cucumber/godog"
)

// Test context

type testContext struct {
	server      *httptest.Server
	tempDir     string
	statusCode  int
	response    string
	contentType string
	name        string
	email       string
}

// Setup and cleanup

func (tc *testContext) setup() error {
	dir, err := os.MkdirTemp("", "stmate-id001-*")
	if err != nil {
		return err
	}

	userStore, err := db.NewUserStore(filepath.Join(dir, "users.json"))
	if err != nil {
		os.RemoveAll(dir)
		return err
	}

	sessionStore, err := db.NewSessionStore(filepath.Join(dir, "sessions.json"))
	if err != nil {
		os.RemoveAll(dir)
		return err
	}

	serverData := &server.ServerData{
		UserStore:         userStore,
		SessionStore:      sessionStore,
		MetroStatusReader: nil,
		Accessibility:     nil,
		Schedule:          nil,
	}

	tc.server = httptest.NewServer(serverData.NewServer())
	tc.tempDir = dir
	tc.statusCode = 0
	tc.response = ""
	tc.contentType = ""
	tc.name = ""
	tc.email = ""

	return nil
}

func (tc *testContext) stop() {
	if tc.server != nil {
		tc.server.Close()
	}

	if tc.tempDir != "" {
		os.RemoveAll(tc.tempDir)
	}
}

//User registration

func (tc *testContext) registerUser(name, email, password string) error {

	user := map[string]string{
		"name":     name,
		"email":    email,
		"password": password,
	}

	userBody, err := json.Marshal(user)
	if err != nil {
		return err
	}

	response, err := http.Post(tc.server.URL+"/register", "application/json", bytes.NewBuffer(userBody))
	if err != nil {
		return err
	}

	defer response.Body.Close()

	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}

	tc.statusCode = response.StatusCode
	tc.contentType = response.Header.Get("Content-Type")
	tc.response = string(responseBody)
	tc.name = name
	tc.email = email

	return nil
}

// Godog configuration

func InitializeAddUserScenario(scenario *godog.ScenarioContext) {
	tc := &testContext{}

	scenario.Step(`^a new user$`, tc.aNewUser)
	scenario.Step(`^the user attempts to register with name (.*) and email (.*) and password (.*)$`, tc.attemptsToRegister)
	scenario.Step(`^the system succeeds with message (.*)$`, tc.registrationSucceedsWithMessage)
	scenario.Step(`^the user account is successfully created$`, tc.accountIsSuccessfullyCreated)
	scenario.Step(`^the error (.*) shall be raised$`, tc.errorShallBeRaised)
	scenario.Step(`^the user account is not created$`, tc.accountIsNotCreated)
	scenario.Step(`^the following registered users exist in the STMate system:$`, tc.registeredUsersExist)

	scenario.After(func(ctx context.Context, sc *godog.Scenario, err error) (context.Context, error) {
		tc.stop()
		return ctx, nil
	})
}

// Registration steps
func (tc *testContext) aNewUser() error {
	return tc.setup()
}

func (tc *testContext) attemptsToRegister(name, email, password string) error {
	return tc.registerUser(name, email, password)
}

// Successful registration
func (tc *testContext) registrationSucceedsWithMessage(message string) error {
	if tc.statusCode != http.StatusCreated {
		return fmt.Errorf("Expected status: %d, got: %d. Response: %s", http.StatusCreated, tc.statusCode, tc.response)
	}

	trimmed := strings.TrimSpace(tc.response)
	if trimmed != message {
		return fmt.Errorf("Expected message: %q, got: %q", message, trimmed)
	}

	return nil
}

func (tc *testContext) accountIsSuccessfullyCreated() error {
	msg := "Account created successfully!"
	if tc.statusCode != http.StatusCreated {
		return fmt.Errorf("Expected status %d, got: %d. Response: %s", http.StatusCreated, tc.statusCode, tc.response)
	}
	trimmed := strings.TrimSpace(tc.response)
	if trimmed != msg {
		return fmt.Errorf("Expected success message: '%s', got: '%s'.", msg, trimmed)
	}
	return nil
}

// Failed registration
func (tc *testContext) errorShallBeRaised(expectedError string) error {
	// If response is json (kept as a fallback if any other endpoints use json)
	if tc.contentType == "application/json" {
		var result map[string]string

		if err := json.Unmarshal([]byte(tc.response), &result); err != nil {
			return fmt.Errorf("Invalid JSON response: %v", err)
		}

		if result["message"] != expectedError {
			return fmt.Errorf("Expected error: %s, got: %s", expectedError, result["message"])
		}

		return nil
	}

	// Plain text check (allowing for optional trailing newline)
	trimmedResponse := strings.TrimSpace(tc.response)
	trimmedExpected := strings.TrimSpace(expectedError)

	if trimmedResponse != trimmedExpected {
		return fmt.Errorf("Expected error: %q, got: %q", trimmedExpected, trimmedResponse)
	}

	return nil
}

func (tc *testContext) accountIsNotCreated() error {
	if tc.statusCode == http.StatusCreated {
		return fmt.Errorf("Expected status other than %d, got: %d", http.StatusCreated, tc.statusCode)
	}

	return nil
}

// Existing users setup
func (tc *testContext) registeredUsersExist(users *godog.Table) error {
	for i, row := range users.Rows {
		if i == 0 {
			continue
		}

		name := row.Cells[0].Value
		email := row.Cells[1].Value
		password := row.Cells[2].Value

		if err := tc.registerUser(name, email, password); err != nil {
			return err
		}

		if tc.statusCode != http.StatusCreated {
			return fmt.Errorf("Failed to create existing user. Status: %d, Response: %s", tc.statusCode, tc.response)
		}
	}

	return nil
}
