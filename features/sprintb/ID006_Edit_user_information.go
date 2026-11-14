package sprintb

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

type userRecord struct {
	Username string
	Email    string
	Password string
}

type testContext struct {
	server       *httptest.Server
	userStore    *db.UserStore
	sessionStore *db.SessionStore
	tempDir      string
	users        map[string]userRecord
	currentUser  userRecord
	token        string
	statusCode   int
	response     string
	contentType  string
	name         string
	email        string
}

// Setup and cleanup

func (tc *testContext) setup() error {
	dir, err := os.MkdirTemp("", "stmate-id006-*")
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
	tc.userStore = userStore
	tc.sessionStore = sessionStore
	tc.tempDir = dir
	tc.users = make(map[string]userRecord)
	tc.currentUser = userRecord{}
	tc.token = ""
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
		tc.server = nil
	}

	if tc.tempDir != "" {
		os.RemoveAll(tc.tempDir)
		tc.tempDir = ""
	}
}

// User registration helper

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

// Account update helper


func (tc *testContext) patchAccount(payload map[string]string) error {
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPatch, tc.server.URL+"/account", bytes.NewBuffer(bodyBytes))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	if tc.token != "" {
		req.Header.Set("Authorization", "Bearer "+tc.token)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	tc.statusCode = resp.StatusCode
	tc.contentType = resp.Header.Get("Content-Type")
	tc.response = string(respBody)

	if tc.statusCode == http.StatusUnauthorized && tc.token != "" {
		return fmt.Errorf("401 even though token=%q was sent! Header=%q", tc.token, req.Header.Get("Authorization"))
	}

	return nil
}

// Godog configuration

func InitializeEditUserInformationScenario(scenario *godog.ScenarioContext) {
	tc := &testContext{}

	scenario.Before(func(ctx context.Context, sc *godog.Scenario) (context.Context, error) {
		if err := tc.setup(); err != nil {
			return ctx, err
		}
		return ctx, nil
	})

	// Background
	scenario.Step(`^the following registered users exist in the STMate system:$`, tc.registeredUsersExist)

	// Given
	scenario.Step(`^user "([^"]*)" is logged in to STMate$`, tc.userIsLoggedIn)
	scenario.Step(`^user is not logged in to STMate$`, tc.userIsNotLoggedIn)

	// When
	scenario.Step(`^(?:the )?user changes the username to "?(.*?)"?$`, tc.userChangesUsernameTo)
	scenario.Step(`^(?:the )?user changes the password to "?(.*?)"?$`, tc.userChangesPasswordTo)
	scenario.Step(`^(?:the )?user changes the email to "?(.*?)"?$`, tc.userChangesEmailTo)

	// Then / And
	scenario.Step(`^the system succeeds with the message "?(.*?)"?$`, tc.systemSucceedsWithMessage)
	scenario.Step(`^the username is updated to "?(.*?)"?$`, tc.usernameIsUpdatedTo)
	scenario.Step(`^the password is updated to "?(.*?)"?$`, tc.passwordIsUpdatedTo)
	scenario.Step(`^the email is updated to "?(.*?)"?$`, tc.emailIsUpdatedTo)
	scenario.Step(`^the error "?(.*?)"? shall be raised$`, tc.errorShallBeRaised)

	scenario.After(func(ctx context.Context, sc *godog.Scenario, err error) (context.Context, error) {
		tc.stop()
		return ctx, nil
	})
}


// Existing users setup

func (tc *testContext) registeredUsersExist(users *godog.Table) error {
	if tc.server == nil {
		if err := tc.setup(); err != nil {
			return err
		}
	}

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

		tc.users[name] = userRecord{
			Username: name,
			Email:    email,
			Password: password,
		}
	}

	return nil
}

// Authentication steps

func (tc *testContext) userIsLoggedIn(username string) error {
	record, exists := tc.users[username]
	if !exists {
		return fmt.Errorf("user %q not found in tc.users: %+v", username, tc.users)
	}

	loginBody, err := json.Marshal(map[string]string{
		"email":    record.Email,
		"password": record.Password,
	})
	if err != nil {
		return err
	}

	resp, err := http.Post(tc.server.URL+"/login", "application/json", bytes.NewBuffer(loginBody))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("login failed for %s: status %d, body %s", username, resp.StatusCode, string(body))
	}

	var result map[string]string
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("failed to parse login JSON %q: %w", string(body), err)
	}

	tc.token = result["token"]
	if tc.token == "" {
		return fmt.Errorf("login returned empty token: %q", string(body))
	}

	tc.currentUser = record
	return nil
}

func (tc *testContext) userIsNotLoggedIn() error {
	tc.token = ""
	tc.currentUser = userRecord{}
	return nil
}


// Update steps

func (tc *testContext) userChangesUsernameTo(newUsername string) error {
	if newUsername == `""` {
		newUsername = ""
	}
	tc.name = newUsername
	tc.currentUser.Username = newUsername

	return tc.patchAccount(map[string]string{
		"name": newUsername,
	})
}

func (tc *testContext) userChangesPasswordTo(newPassword string) error {
	tc.currentUser.Password = newPassword

	return tc.patchAccount(map[string]string{
		"password": newPassword,
	})
}

func (tc *testContext) userChangesEmailTo(newEmail string) error {
	tc.email = newEmail
	tc.currentUser.Email = newEmail

	return tc.patchAccount(map[string]string{
		"email": newEmail,
	})
}

// Assertion steps

func (tc *testContext) systemSucceedsWithMessage(message string) error {
	if tc.statusCode != http.StatusOK {
		return fmt.Errorf("Expected status: %d, got: %d. Response: %s", http.StatusOK, tc.statusCode, tc.response)
	}

	trimmed := strings.TrimSpace(tc.response)
	if trimmed != message {
		return fmt.Errorf("Expected message: %q, got: %q", message, trimmed)
	}

	return nil
}

func (tc *testContext) usernameIsUpdatedTo(expected string) error {
	user, ok := tc.userStore.GetByEmail(tc.currentUser.Email)
	if !ok {
		return fmt.Errorf("Could not find user with email %q in UserStore", tc.currentUser.Email)
	}

	if user.Name != expected {
		return fmt.Errorf("Expected updated username: %q, got: %q", expected, user.Name)
	}

	return nil
}

func (tc *testContext) passwordIsUpdatedTo(expected string) error {
	loginPayload, err := json.Marshal(map[string]string{
		"email":    tc.currentUser.Email,
		"password": expected,
	})
	if err != nil {
		return err
	}

	resp, err := http.Post(tc.server.URL+"/login", "application/json", bytes.NewBuffer(loginPayload))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("Expected login with updated password %q to succeed, got status: %d", expected, resp.StatusCode)
	}

	return nil
}

func (tc *testContext) emailIsUpdatedTo(expected string) error {
	user, ok := tc.userStore.GetByEmail(expected)
	if !ok {
		return fmt.Errorf("Expected user with updated email %q to exist in UserStore", expected)
	}

	if user.Email != expected {
		return fmt.Errorf("Expected updated email: %q, got: %q", expected, user.Email)
	}

	return nil
}

func (tc *testContext) errorShallBeRaised(expectedError string) error {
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

	trimmedResponse := strings.TrimSpace(tc.response)
	trimmedExpected := strings.TrimSpace(expectedError)

	if trimmedResponse != trimmedExpected {
		return fmt.Errorf("Expected error: %q, got: %q", trimmedExpected, trimmedResponse)
	}

	return nil
}