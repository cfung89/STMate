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

type loginTestContext struct {
	server      *httptest.Server
	tempDir     string
	statusCode  int
	response    string
	contentType string
	name        string
	email       string
	password    string
	token       string
	expiry      string

	registeredUsers map[string]string
}

func (tc *loginTestContext) setup() error {
	dir, err := os.MkdirTemp("", "stmate-id-005-*")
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
	tc.password = ""
	tc.token = ""
	tc.expiry = ""
	tc.registeredUsers = make(map[string]string)

	return nil
}

func (tc *loginTestContext) teardown() {
	if tc.server != nil {
		tc.server.Close()
	}

	if tc.tempDir != "" {
		os.RemoveAll(tc.tempDir)
	}
}

// HTTP requests
func (tc *loginTestContext) postJson(path string, body any) error {
	userBody, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("failed to encode request: %w", err)
	}

	response, err := http.Post(
		tc.server.URL+path,
		"application/json",
		bytes.NewBuffer(userBody),
	)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer response.Body.Close()

	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	tc.statusCode = response.StatusCode
	tc.contentType = response.Header.Get("Content-Type")
	tc.response = string(responseBody)

	tc.token = ""
	tc.expiry = ""

	var result map[string]string
	if err := json.Unmarshal(responseBody, &result); err == nil {
		tc.token = result["token"]
		tc.expiry = result["expiry"]
	}

	return nil
}

// user registration for scenario setup
func (tc *loginTestContext) registerUser(
	name, email, password string,
) error {
	if err := tc.postJson("/register", map[string]string{
		"name":     name,
		"email":    email,
		"password": password,
	}); err != nil {
		return err
	}

	if tc.statusCode != http.StatusCreated {
		return fmt.Errorf(
			"failed to register test user %q: status %d, response %s", email, tc.statusCode, tc.response,
		)
	}

	tc.registeredUsers[strings.ToLower(strings.TrimSpace(email))] = password
	return nil
}

// login request
func (tc *loginTestContext) attemptLogin(
	email, password string,
) error {
	tc.email = email
	tc.password = password

	return tc.postJson("/login", map[string]string{
		"email":    email,
		"password": password,
	})
}

// godog configuration
func InitializeLoginScenario(scenario *godog.ScenarioContext) {
	tc := &loginTestContext{}

	scenario.Step(`^a new user$`, tc.aNewUser)
	scenario.Step(`^the user is not logged in$`, tc.userIsNotLoggedIn)
	scenario.Step(`^the following registered users exist in the STMate system:$`, tc.registeredUsersExist)
	scenario.Step(`^the user attempts to login with the email address "([^"]*)"$`, tc.attemptLogin)
	scenario.Step(`^"([^"]*)" exists$`, tc.emailExists)
	scenario.Step(`^"([^"]*)" does not exist$`, tc.emailDoesNotExist)
	scenario.Step(
		`^"([^"]*)" matches the password for "([^"]*)"$`,
		func(password, email string) error {
			return tc.passwordMatches(password, email)
		},
	)
	scenario.Step(
		`^"([^"]*)" does not match the password for "([^"]*)"$`,
		func(password, email string) error {
			return tc.passwordDoesNotMatch(password, email)
		},
	)
	scenario.Step(
		`^the system succeeds with message "([^"]*)"$`,
		tc.loginSucceedsWithMessage,
	)
	scenario.Step(
		`^the error "([^"]*)" shall be raised$`,
		tc.errorShallBeRaised,
	)
	scenario.Step(`^the user remains logged out$`, tc.userRemainsLoggedOut)
	scenario.Step(`^the email field is empty$`, tc.emailFieldIsEmpty)
	scenario.Step(`^the password field is empty$`, tc.passwordFieldIsEmpty)

	scenario.After(func(
		ctx context.Context,
		_ *godog.Scenario,
		_ error,
	) (context.Context, error) {
		tc.teardown()
		return ctx, nil
	})
}

// setup steps
func (tc *loginTestContext) aNewUser() error {
	return tc.setup()
}

func (tc *loginTestContext) userIsNotLoggedIn() error {
	if tc.token != "" {
		return fmt.Errorf("expected user to start logged out")
	}
	return nil
}

// existing users setup
func (tc *loginTestContext) registeredUsersExist(
	users *godog.Table,
) error {
	for i, row := range users.Rows {
		if i == 0 { // skip header
			continue
		}

		if len(row.Cells) != 3 {
			return fmt.Errorf("expected 3 columns in row %d", i+1)
		}

		name := row.Cells[0].Value
		email := row.Cells[1].Value
		password := row.Cells[2].Value

		if err := tc.registerUser(name, email, password); err != nil {
			return err
		}
	}

	return nil
}

// preconditions
func (tc *loginTestContext) emailExists(email string) error {
	key := strings.ToLower(strings.TrimSpace(email))

	if _, exists := tc.registeredUsers[key]; !exists {
		return fmt.Errorf("expected email %q to be registered in test setup", email)
	}

	return nil
}

func (tc *loginTestContext) emailDoesNotExist(email string) error {
	key := strings.ToLower(strings.TrimSpace(email))

	if _, exists := tc.registeredUsers[key]; exists {
		return fmt.Errorf("expected email %q not to exist", email)
	}

	return nil
}

func (tc *loginTestContext) passwordMatches(
	password, email string,
) error {
	key := strings.ToLower(strings.TrimSpace(email))
	expected, exists := tc.registeredUsers[key]

	if !exists {
		return fmt.Errorf("email %q is not registered in test setup", email)
	}

	if password != expected {
		return fmt.Errorf("password does not match registered user %q", email)
	}

	return nil
}

func (tc *loginTestContext) passwordDoesNotMatch(
	password, email string,
) error {
	key := strings.ToLower(strings.TrimSpace(email))
	expected, exists := tc.registeredUsers[key]

	if !exists {
		return fmt.Errorf("email %q is not registered in test setup", email)
	}

	if password == expected {
		return fmt.Errorf("password unexpectedly matches registered user %q", email)
	}

	return nil
}

// successful login
func (tc *loginTestContext) loginSucceedsWithMessage(
	expectedMessage string,
) error {
	if tc.statusCode != http.StatusOK {
		return fmt.Errorf(
			"expected status %d, got %d. Response: %s",
			http.StatusOK,
			tc.statusCode,
			tc.response,
		)
	}

	var result map[string]string
	if err := json.Unmarshal([]byte(tc.response), &result); err != nil {
		return fmt.Errorf("invalid JSON response: %w", err)
	}

	if result["message"] != expectedMessage {
		return fmt.Errorf(
			"expected message %q, got %q",
			expectedMessage,
			result["message"],
		)
	}

	if tc.token == "" {
		return fmt.Errorf("successful login did not return a token")
	}

	if tc.expiry == "" {
		return fmt.Errorf("successful login did not return an expiry")
	}

	return nil
}

// failed login
func (tc *loginTestContext) errorShallBeRaised(
	expectedError string,
) error {
	if tc.statusCode == http.StatusOK {
		return fmt.Errorf(
			"expected error %q, but login succeeded",
			expectedError,
		)
	}

	if tc.contentType == "application/json" ||
		strings.HasPrefix(tc.contentType, "application/json;") {
		var result map[string]string

		if err := json.Unmarshal([]byte(tc.response), &result); err != nil {
			return fmt.Errorf("invalid JSON error response: %w", err)
		}

		if result["message"] != expectedError {
			return fmt.Errorf(
				"expected error %q, got %q",
				expectedError,
				result["message"],
			)
		}

		return nil
	}

	if strings.TrimSpace(tc.response) != expectedError {
		return fmt.Errorf(
			"expected error %q, got %q",
			expectedError,
			strings.TrimSpace(tc.response),
		)
	}

	return nil
}

func (tc *loginTestContext) userRemainsLoggedOut() error {
	if tc.statusCode == http.StatusOK {
		return fmt.Errorf("expected failed login, got HTTP 200")
	}

	if tc.token != "" {
		return fmt.Errorf("failed login unexpectedly returned a token")
	}

	return nil
}

// empty-field checks
func (tc *loginTestContext) emailFieldIsEmpty() error {
	if tc.email != "" {
		return fmt.Errorf("expected empty email, got %q", tc.email)
	}
	return nil
}

func (tc *loginTestContext) passwordFieldIsEmpty() error {
	if tc.password != "" {
		return fmt.Errorf("expected empty password")
	}
	return nil
}
