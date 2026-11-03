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
	"strconv"
	"time"

	"github.com/cfung89/stmate/internal/auth"
	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/server"
	"github.com/cfung89/stmate/internal/stm"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
)

type metroStatusTestContext struct {
	server           *httptest.Server
	tempDir          string
	sessions         *db.SessionStore
	statuses         []stm.MetroLineStatus
	expectedStatuses []stm.MetroLineStatus
	token            string
	statusCode       int
	response         string
}

func (tc *metroStatusTestContext) setup() error {
	dir, err := os.MkdirTemp("", "stmate-id004-*")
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

	tc.server = httptest.NewServer((&server.ServerData{
		UserStore:    users,
		SessionStore: sessions,
		MetroStatusReader: func() ([]stm.MetroLineStatus, error) {
			return tc.statuses, nil
		},
	}).NewServer())
	tc.tempDir = dir
	tc.statuses = nil
	tc.expectedStatuses = nil
	tc.token = ""
	tc.statusCode = 0
	tc.response = ""

	return nil
}

func (tc *metroStatusTestContext) stop() {
	if tc.server != nil {
		tc.server.Close()
	}
	if tc.tempDir != "" {
		os.RemoveAll(tc.tempDir)
	}
}

func InitializeMetroStatusScenario(ctx *godog.ScenarioContext) {
	tc := &metroStatusTestContext{}

	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		return ctx, tc.setup()
	})
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		tc.stop()
		return ctx, nil
	})

	ctx.Step(`^the current metro lines and statuses are as follows$`, tc.setStatuses)
	ctx.Step(`^user "([^"]*)" is logged in to STMate$`, tc.userIsLoggedIn)
	ctx.Step(`^user is not logged in to STMate$`, tc.userIsNotLoggedIn)
	ctx.Step(`^user "([^"]*)" requests the status for all lines$`, tc.requestAllStatuses)
	ctx.Step(`^user requests the status for all lines$`, tc.requestAllStatusesWithoutUser)
	ctx.Step(`^user "([^"]*)" requests the status for the line "([^"]*)"$`, tc.requestLineStatus)
	ctx.Step(`^user requests the status for the line "([^"]*)"$`, tc.requestLineStatusWithoutUser)
	ctx.Step(`^the following details are returned$`, tc.detailsAreReturned)
	ctx.Step(`^the status "([^"]*)" is returned$`, tc.statusIsReturned)
	ctx.Step(`^the error "([^"]*)" shall be raised$`, tc.errorShallBeRaised)
}

func (tc *metroStatusTestContext) setStatuses(table *godog.Table) error {
	statuses, err := readMetroStatusTable(table)
	if err != nil {
		return err
	}
	tc.statuses = statuses
	tc.expectedStatuses = statuses
	return nil
}

func readMetroStatusTable(table *godog.Table) ([]stm.MetroLineStatus, error) {
	statuses := make([]stm.MetroLineStatus, 0, len(table.Rows)-1)
	for i, row := range table.Rows {
		if i == 0 {
			continue
		}
		if len(row.Cells) != 6 {
			return nil, fmt.Errorf("expected 6 columns in row %d", i+1)
		}

		cause, err := tableJSONValue(row.Cells[2].Value)
		if err != nil {
			return nil, fmt.Errorf("invalid cause in row %d: %w", i+1, err)
		}
		effect, err := tableJSONValue(row.Cells[3].Value)
		if err != nil {
			return nil, fmt.Errorf("invalid effect in row %d: %w", i+1, err)
		}
		start, err := tableTimestamp(row.Cells[4].Value, false)
		if err != nil {
			return nil, fmt.Errorf("invalid start in row %d: %w", i+1, err)
		}
		end, err := tableTimestamp(row.Cells[5].Value, true)
		if err != nil {
			return nil, fmt.Errorf("invalid end in row %d: %w", i+1, err)
		}

		statuses = append(statuses, stm.MetroLineStatus{
			Line:   row.Cells[0].Value,
			Status: row.Cells[1].Value,
			Cause:  cause,
			Effect: effect,
			Start:  start,
			End:    end,
		})
	}
	if len(statuses) == 0 {
		return nil, fmt.Errorf("expected at least one metro status")
	}
	return statuses, nil
}

func tableJSONValue(value string) (json.RawMessage, error) {
	if value == "null" {
		return json.RawMessage("null"), nil
	}
	encoded, err := json.Marshal(value)
	return encoded, err
}

func tableTimestamp(value string, nullable bool) (*int64, error) {
	if nullable && value == "null" {
		return nil, nil
	}
	timestamp, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return nil, err
	}
	return &timestamp, nil
}

func (tc *metroStatusTestContext) userIsLoggedIn(_ string) error {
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

func (tc *metroStatusTestContext) userIsNotLoggedIn() error {
	tc.token = ""
	return nil
}

func (tc *metroStatusTestContext) requestAllStatuses(_ string) error {
	return tc.request("/metro/status")
}

func (tc *metroStatusTestContext) requestAllStatusesWithoutUser() error {
	return tc.request("/metro/status")
}

func (tc *metroStatusTestContext) requestLineStatus(_, line string) error {
	return tc.request("/metro/status/" + line)
}

func (tc *metroStatusTestContext) requestLineStatusWithoutUser(line string) error {
	return tc.request("/metro/status/" + line)
}

func (tc *metroStatusTestContext) request(path string) error {
	req, err := http.NewRequest(http.MethodGet, tc.server.URL+path, nil)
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

func (tc *metroStatusTestContext) detailsAreReturned(table *godog.Table) error {
	expected, err := readMetroStatusTable(table)
	if err != nil {
		return err
	}
	if tc.statusCode != http.StatusOK {
		return fmt.Errorf("expected status 200, got %d: %s", tc.statusCode, tc.response)
	}

	var actual []stm.MetroLineStatus
	if len(expected) == 1 {
		var status stm.MetroLineStatus
		if err := json.Unmarshal([]byte(tc.response), &status); err != nil {
			return err
		}
		actual = append(actual, status)
	} else if err := json.Unmarshal([]byte(tc.response), &actual); err != nil {
		return err
	}
	if len(actual) != len(expected) {
		return fmt.Errorf("expected %d statuses, got %d", len(expected), len(actual))
	}
	for i := range expected {
		if !sameMetroStatus(actual[i], expected[i]) {
			return fmt.Errorf("status at row %d does not match: expected %+v, got %+v", i+1, expected[i], actual[i])
		}
	}
	return nil
}

func (tc *metroStatusTestContext) statusIsReturned(expectedStatus string) error {
	if tc.statusCode != http.StatusOK {
		return fmt.Errorf("expected status 200, got %d: %s", tc.statusCode, tc.response)
	}
	var actual stm.MetroLineStatus
	if err := json.Unmarshal([]byte(tc.response), &actual); err != nil {
		return err
	}
	for _, expected := range tc.expectedStatuses {
		if expected.Line == actual.Line {
			if !sameMetroStatus(actual, expected) {
				return fmt.Errorf("status for %q does not match fixture: expected %+v, got %+v", actual.Line, expected, actual)
			}
			if actual.Status != expectedStatus {
				return fmt.Errorf("expected status %q, got %q", expectedStatus, actual.Status)
			}
			return nil
		}
	}
	return fmt.Errorf("response contains unexpected metro line %q", actual.Line)
}

func sameMetroStatus(actual, expected stm.MetroLineStatus) bool {
	return actual.Line == expected.Line &&
		actual.Status == expected.Status &&
		bytes.Equal(actual.Cause, expected.Cause) &&
		bytes.Equal(actual.Effect, expected.Effect) &&
		sameTimestamp(actual.Start, expected.Start) &&
		sameTimestamp(actual.End, expected.End)
}

func sameTimestamp(a, b *int64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func (tc *metroStatusTestContext) errorShallBeRaised(expectedMessage string) error {
	expectedStatus := 0
	switch expectedMessage {
	case "Unauthorized request for unauthenticated user.":
		expectedStatus = http.StatusUnauthorized
	case "Unknown metro line.":
		expectedStatus = http.StatusBadRequest
	default:
		return fmt.Errorf("unknown expected error: %s", expectedMessage)
	}
	if tc.statusCode != expectedStatus {
		return fmt.Errorf("expected status %d, got %d: %s", expectedStatus, tc.statusCode, tc.response)
	}

	var result map[string]string
	if err := json.Unmarshal([]byte(tc.response), &result); err != nil {
		return err
	}
	if result["message"] != expectedMessage {
		return fmt.Errorf("expected error %q, got %q", expectedMessage, result["message"])
	}
	return nil
}
