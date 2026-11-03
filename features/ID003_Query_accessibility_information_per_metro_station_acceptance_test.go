package features

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/cfung89/stmate/internal/auth"
	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/server"
	"github.com/cfung89/stmate/internal/stm"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
)

// Test context
type accessibilityTestContext struct {
	server          *httptest.Server
	tempDir         string
	sessions        *db.SessionStore
	fixtures        db.AccessibilityTestFixtures
	expectedFixture db.AccessibilityFixture
	station         string
	statusCode      int
	response        string
	token           string
}

// Setup and cleanup
func (tc *accessibilityTestContext) setup() error {
	dir, err := os.MkdirTemp("", "stmate-id003-*")
	if err != nil {
		return err
	}

	users, err := db.NewUserStore(filepath.Join(dir, "users.json"))
	if err != nil {
		os.RemoveAll(dir)
		return err
	}

	sessions, err := db.NewSessionStore(filepath.Join(dir, "sessions.json"))
	if err != nil {
		os.RemoveAll(dir)
		return err
	}
	tc.sessions = sessions

	tc.fixtures = db.CreateAccessibilityFixtures()

	// Convert fixtures into the accessibility map.
	accessibility := make(stm.AccessibilityMap)

	for station, fixture := range tc.fixtures.Stations {
		accessibility[station] = stm.StationAccessibility{
			StationName:      fixture.StationName,
			HasElevator:      fixture.HasElevator,
			HasEscalatorUp:   fixture.HasEscalatorUp,
			HasEscalatorDown: fixture.HasEscalatorDown,
			DataUnavailable:  fixture.DataUnavailable,
		}
	}

	tc.server = httptest.NewServer(
		(&server.ServerData{
			UserStore:     users,
			SessionStore:  sessions,
			Accessibility: accessibility,
		}).NewServer(),
	)

	tc.tempDir = dir
	tc.statusCode = 0
	tc.response = ""
	tc.token = ""
	tc.station = ""
	tc.expectedFixture = db.AccessibilityFixture{}

	return nil
}

func (tc *accessibilityTestContext) stop() {
	if tc.server != nil {
		tc.server.Close()
	}

	if tc.tempDir != "" {
		os.RemoveAll(tc.tempDir)
	}
}

func InitializeAccessibilityScenario(ctx *godog.ScenarioContext) {
	tc := &accessibilityTestContext{}

	ctx.Before(func(ctx context.Context, sc *godog.Scenario) (context.Context, error) {
		return ctx, tc.setup()
	})

	ctx.After(func(ctx context.Context, sc *godog.Scenario, err error) (context.Context, error) {
		tc.stop()
		return ctx, nil
	})

	ctx.Step(`^user "([^"]*)" is logged in to STMate$`, tc.userIsLoggedIn)
	ctx.Step(`^user is not logged in to STMate$`, tc.userIsNotLoggedIn)

	ctx.Step(`^station "([^"]*)" has elevator access$`, tc.stationHasElevator)
	ctx.Step(`^station "([^"]*)" has no elevator access$`, tc.stationHasNoElevator)
	ctx.Step(`^station "([^"]*)" has escalator access going up and down$`, tc.stationHasEscalatorsUpAndDown)
	ctx.Step(`^station "([^"]*)" has escalator access going up$`, tc.stationHasEscalatorUp)
	ctx.Step(`^station "([^"]*)" has no escalator access$`, tc.stationHasNoEscalators)
	ctx.Step(`^station "([^"]*)" has unavailable accessibility data$`, tc.stationHasUnavailableData)
	ctx.Step(`^station "([^"]*)" does not exist$`, tc.stationDoesNotExist)

	ctx.Step(`^the user requests the accessibility information of the station "([^"]*)"$`, tc.requestAccessibility)
	ctx.Step(`^the system succeeds with message "([^"]*)"$`, tc.accessibilitySucceedsWithMessage)
	ctx.Step(`^the error "([^"]*)" shall be raised$`, tc.errorShallBeRaised)
}

// User login

func (tc *accessibilityTestContext) userIsLoggedIn(_ string) error {
	session, err := auth.NewSession(uuid.New(), time.Hour)
	if err != nil {
		return err
	}

	if err := tc.sessions.Add(session); err != nil {
		return err
	}

	tc.token = string(session.Token)
	return nil
}

func (tc *accessibilityTestContext) userIsNotLoggedIn() error {
	tc.token = ""
	return nil
}

// Fixture steps

func (tc *accessibilityTestContext) stationHasElevator(station string) error {
	return tc.checkStationCondition(station, func(f db.AccessibilityFixture) bool {
		return f.HasElevator
	}, "elevator access")
}

func (tc *accessibilityTestContext) stationHasNoElevator(station string) error {
	return tc.checkStationCondition(station, func(f db.AccessibilityFixture) bool {
		return !f.HasElevator
	}, "no elevator access")
}

func (tc *accessibilityTestContext) stationHasEscalatorsUpAndDown(station string) error {
	return tc.checkStationCondition(station, func(f db.AccessibilityFixture) bool {
		return f.HasEscalatorUp && f.HasEscalatorDown
	}, "escalator access going up and down")
}

func (tc *accessibilityTestContext) stationHasEscalatorUp(station string) error {
	return tc.checkStationCondition(station, func(f db.AccessibilityFixture) bool {
		return f.HasEscalatorUp && !f.HasEscalatorDown
	}, "escalator access going up only")
}

func (tc *accessibilityTestContext) stationHasNoEscalators(station string) error {
	return tc.checkStationCondition(station, func(f db.AccessibilityFixture) bool {
		return !f.HasEscalatorUp && !f.HasEscalatorDown
	}, "no escalator access")
}

func (tc *accessibilityTestContext) stationHasUnavailableData(station string) error {
	fixture, exists := tc.fixtures.Stations[station]
	if !exists || !fixture.DataUnavailable {
		return fmt.Errorf("Expected unavailable accessibility data for station %s", station)
	}

	tc.station = station
	tc.expectedFixture = fixture
	return nil
}

func (tc *accessibilityTestContext) stationDoesNotExist(station string) error {
	if _, exists := tc.fixtures.Stations[station]; exists {
		return fmt.Errorf("Expected station %s not to exist in fixtures", station)
	}

	tc.station = station
	return nil
}

func (tc *accessibilityTestContext) checkStationCondition(
	station string,
	condition func(db.AccessibilityFixture) bool,
	description string,
) error {
	fixture, exists := tc.fixtures.Stations[station]
	if !exists {
		return fmt.Errorf("Station %s does not exist in fixtures", station)
	}

	if !condition(fixture) {
		return fmt.Errorf("Station %s does not have %s in fixtures", station, description)
	}

	tc.station = station
	tc.expectedFixture = fixture
	return nil
}

// Accessibility request

func (tc *accessibilityTestContext) requestAccessibility(station string) error {
	requestURL := tc.server.URL + "/accessibility?station=" + url.QueryEscape(station)

	req, err := http.NewRequest(http.MethodGet, requestURL, nil)
	if err != nil {
		return err
	}

	if tc.token != "" {
		req.Header.Set("Authorization", "Bearer "+tc.token)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	tc.statusCode = resp.StatusCode
	tc.response = string(body)

	return nil
}

// Successful accessibility response

func (tc *accessibilityTestContext) accessibilitySucceedsWithMessage(expectedMessage string) error {
	if tc.statusCode != http.StatusOK {
		return fmt.Errorf(
			"Expected status 200, got %d: %s",
			tc.statusCode,
			tc.response,
		)
	}

	var result struct {
		StationName      string `json:"station_name"`
		HasElevator      bool   `json:"has_elevator"`
		HasEscalatorUp   bool   `json:"has_escalator_up"`
		HasEscalatorDown bool   `json:"has_escalator_down"`
	}

	if err := json.Unmarshal([]byte(tc.response), &result); err != nil {
		return err
	}

	// Compare the API response with the fixture.
	if result.StationName != tc.expectedFixture.StationName ||
		result.HasElevator != tc.expectedFixture.HasElevator ||
		result.HasEscalatorUp != tc.expectedFixture.HasEscalatorUp ||
		result.HasEscalatorDown != tc.expectedFixture.HasEscalatorDown {
		return fmt.Errorf(
			"API response does not match fixture for station %s",
			tc.station,
		)
	}

	// Build the expected accessibility message from the response.
	actualMessage := ""

	switch {
	case result.HasElevator && result.HasEscalatorUp && result.HasEscalatorDown:
		actualMessage = "This station has elevator access and escalator access going up and down."

	case result.HasElevator && !result.HasEscalatorUp && !result.HasEscalatorDown:
		actualMessage = "This station has elevator access only."

	case result.HasElevator && result.HasEscalatorUp && !result.HasEscalatorDown:
		actualMessage = "This station has elevator access and escalator access going up."

	case !result.HasElevator && result.HasEscalatorUp && result.HasEscalatorDown:
		actualMessage = "This station has escalator access going up and down only."

	case !result.HasElevator && result.HasEscalatorUp && !result.HasEscalatorDown:
		actualMessage = "This station has escalator access going up only."

	case !result.HasElevator && !result.HasEscalatorUp && !result.HasEscalatorDown:
		actualMessage = "This station has no elevator access and no escalator access."
	}

	if actualMessage != expectedMessage {
		return fmt.Errorf(
			"Expected message %q, got %q",
			expectedMessage,
			actualMessage,
		)
	}

	return nil
}

// Error responses

func (tc *accessibilityTestContext) errorShallBeRaised(expectedMessage string) error {
	expectedStatus := 0

	switch expectedMessage {
	case "Unauthorized request for unauthenticated user.":
		expectedStatus = http.StatusUnauthorized

	case "Station not found.":
		expectedStatus = http.StatusNotFound

	case "An error has occurred; accessibility information is unavailable for this station.":
		expectedStatus = http.StatusInternalServerError

	default:
		return fmt.Errorf("Unknown expected error: %s", expectedMessage)
	}

	if tc.statusCode != expectedStatus {
		return fmt.Errorf(
			"Expected status %d, got %d: %s",
			expectedStatus,
			tc.statusCode,
			tc.response,
		)
	}

	var result map[string]interface{}
	if err := json.Unmarshal([]byte(tc.response), &result); err != nil {
		return err
	}

	actualMessage, ok := result["message"].(string)
	if !ok {
		return fmt.Errorf("Response does not contain an error message: %s", tc.response)
	}

	if actualMessage != expectedMessage {
		return fmt.Errorf(
			"Expected error %q, got %q",
			expectedMessage,
			actualMessage,
		)
	}

	return nil
}
