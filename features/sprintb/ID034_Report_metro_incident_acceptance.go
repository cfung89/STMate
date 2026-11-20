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
	"github.com/cfung89/stmate/internal/model"
	"github.com/cfung89/stmate/internal/server"
	"github.com/cfung89/stmate/internal/stm"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
)

type incidentTestContext struct {
	server          *httptest.Server
	tempDir         string
	userStore       *db.UserStore
	sessionStore    *db.SessionStore
	incidentPath    string
	schedule        *stm.Schedule
	stations        map[string]bool
	incidentTypes   map[string]bool
	user            userRecord
	token           string
	statusCode      int
	response        string
	reportedType    string
	reportedStation string
	reportedMessage string
}

func InitializeReportMetroIncidentScenario(scenario *godog.ScenarioContext) {
	tc := &incidentTestContext{}

	scenario.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		return ctx, tc.setup()
	})
	scenario.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		tc.stop()
		return ctx, nil
	})

	scenario.Step(`^the metro network contains the following station-line services:$`, tc.stationLineServicesExist)
	scenario.Step(`^the metro network contains the following incident types:$`, tc.incidentTypesExist)
	scenario.Step(`^user "([^"]*)" exists in STMate$`, tc.userExists)
	scenario.Step(`^user "([^"]*)" is logged in to STMate$`, tc.userIsLoggedIn)
	scenario.Step(`^user "([^"]*)" is not logged in to STMate$`, tc.userIsNotLoggedIn)
	scenario.Step(`^the user reports the incident "?([^"]*)"? for station "?([^"]*)"?$`, tc.reportIncident)
	scenario.Step(`^the user reports the incident "([^"]*)" for station "([^"]*)" with the (optional )?message "([^"]*)"$`, tc.reportIncidentWithMessage)
	scenario.Step(`^the system succeeds with message "([^"]*)"$`, tc.systemSucceedsWithMessage)
	scenario.Step(`^the error "([^"]*)" shall be raised$`, tc.errorShallBeRaised)
}

func (tc *incidentTestContext) setup() error {
	dir, err := os.MkdirTemp("", "stmate-id034-*")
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
	incidentPath := filepath.Join(dir, "incidents.json")
	incidentStore, err := db.NewIncidentStore(incidentPath)
	if err != nil {
		os.RemoveAll(dir)
		return err
	}

	schedule := &stm.Schedule{Stations: make(map[string]stm.Station)}
	tc.server = httptest.NewServer((&server.ServerData{
		UserStore:     userStore,
		SessionStore:  sessionStore,
		IncidentStore: incidentStore,
		Schedule:      schedule,
	}).NewServer())
	tc.tempDir = dir
	tc.userStore = userStore
	tc.sessionStore = sessionStore
	tc.incidentPath = incidentPath
	tc.schedule = schedule
	tc.stations = make(map[string]bool)
	tc.incidentTypes = make(map[string]bool)
	tc.user = userRecord{}
	tc.token = ""
	tc.statusCode = 0
	tc.response = ""
	return nil
}

func (tc *incidentTestContext) stop() {
	if tc.server != nil {
		tc.server.Close()
		tc.server = nil
	}
	if tc.tempDir != "" {
		os.RemoveAll(tc.tempDir)
		tc.tempDir = ""
	}
}

func (tc *incidentTestContext) stationLineServicesExist(table *godog.Table) error {
	if len(table.Rows) < 2 {
		return fmt.Errorf("expected at least one station-line service")
	}
	tc.stations = make(map[string]bool)
	for i, row := range table.Rows {
		if i == 0 {
			continue
		}
		if len(row.Cells) < 1 {
			return fmt.Errorf("station-line service row %d has no station", i+1)
		}
		name := strings.TrimSpace(row.Cells[0].Value)
		if name == "" {
			return fmt.Errorf("station-line service row %d has an empty station", i+1)
		}
		tc.stations[name] = true
		tc.schedule.Stations[fmt.Sprintf("station-%d", i)] = stm.Station{Name: name}
	}
	return nil
}

func (tc *incidentTestContext) incidentTypesExist(table *godog.Table) error {
	if len(table.Rows) < 2 {
		return fmt.Errorf("expected at least one incident type")
	}
	tc.incidentTypes = make(map[string]bool)
	for i, row := range table.Rows {
		if i == 0 {
			continue
		}
		if len(row.Cells) < 1 {
			return fmt.Errorf("incident type row %d has no incident type", i+1)
		}
		name := strings.TrimSpace(row.Cells[0].Value)
		if name == "" {
			return fmt.Errorf("incident type row %d has an empty incident type", i+1)
		}
		tc.incidentTypes[name] = true
	}
	return nil
}

func (tc *incidentTestContext) userExists(name string) error {
	email := "john@example.com"
	password := "Acceptance-test-password1"
	body, err := json.Marshal(map[string]string{
		"name":     name,
		"email":    email,
		"password": password,
	})
	if err != nil {
		return err
	}
	resp, err := http.Post(tc.server.URL+"/register", "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	response, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("failed to create user %q: status %d: %s", name, resp.StatusCode, response)
	}
	tc.user = userRecord{Username: name, Email: email, Password: password}
	return nil
}

func (tc *incidentTestContext) userIsLoggedIn(name string) error {
	if tc.user.Username != name {
		return fmt.Errorf("user %q does not exist in this scenario", name)
	}
	body, err := json.Marshal(map[string]string{
		"email":    tc.user.Email,
		"password": tc.user.Password,
	})
	if err != nil {
		return err
	}
	resp, err := http.Post(tc.server.URL+"/login", "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	response, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("login failed for %q: status %d: %s", name, resp.StatusCode, response)
	}
	var result map[string]string
	if err := json.Unmarshal(response, &result); err != nil {
		return fmt.Errorf("failed to parse login response: %w", err)
	}
	tc.token = result["token"]
	if tc.token == "" {
		return fmt.Errorf("login returned an empty token")
	}
	return nil
}

func (tc *incidentTestContext) userIsNotLoggedIn(name string) error {
	if tc.user.Username != name {
		return fmt.Errorf("user %q does not exist in this scenario", name)
	}
	tc.token = ""
	return nil
}

func (tc *incidentTestContext) reportIncident(incidentType, station string) error {
	return tc.sendIncident(incidentType, station, "")
}

func (tc *incidentTestContext) reportIncidentWithMessage(incidentType, station, _ string, message string) error {
	return tc.sendIncident(incidentType, station, message)
}

func (tc *incidentTestContext) sendIncident(incidentType, station, message string) error {
	tc.reportedType = incidentType
	tc.reportedStation = station
	tc.reportedMessage = message
	body, err := json.Marshal(map[string]string{
		"incident_type": incidentType,
		"station":       station,
		"message":       message,
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, tc.server.URL+"/api/incidents", bytes.NewReader(body))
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
	response, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	tc.statusCode = resp.StatusCode
	tc.response = string(response)
	return nil
}

func (tc *incidentTestContext) systemSucceedsWithMessage(expected string) error {
	if tc.statusCode != http.StatusOK {
		return fmt.Errorf("expected status %d, got %d: %s", http.StatusOK, tc.statusCode, tc.response)
	}
	if actual := strings.TrimSpace(tc.response); actual != expected {
		return fmt.Errorf("expected message %q, got %q", expected, actual)
	}
	var incidents map[uuid.UUID]model.Incident
	data, err := os.ReadFile(tc.incidentPath)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, &incidents); err != nil {
		return fmt.Errorf("failed to read saved incidents: %w", err)
	}
	if len(incidents) != 1 {
		return fmt.Errorf("expected one saved incident, got %d", len(incidents))
	}
	user, exists := tc.userStore.GetByEmail(tc.user.Email)
	if !exists {
		return fmt.Errorf("registered user %q is missing", tc.user.Email)
	}
	for _, incident := range incidents {
		if incident.UserID != user.ID ||
			incident.Station != tc.reportedStation ||
			incident.IncidentType.String() != tc.reportedType ||
			incident.Message != tc.reportedMessage ||
			!tc.stations[incident.Station] ||
			!tc.incidentTypes[incident.IncidentType.String()] {
			return fmt.Errorf("saved incident does not match the reported details: %+v", incident)
		}
	}
	return nil
}

func (tc *incidentTestContext) errorShallBeRaised(expected string) error {
	expectedStatus := http.StatusBadRequest
	if expected == "Unauthorized request for unauthenticated user." {
		expectedStatus = http.StatusUnauthorized
	}
	if tc.statusCode != expectedStatus {
		return fmt.Errorf("expected status %d, got %d: %s", expectedStatus, tc.statusCode, tc.response)
	}
	if actual := strings.TrimSpace(tc.response); actual != expected {
		return fmt.Errorf("expected error %q, got %q", expected, actual)
	}
	return nil
}
