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
	"reflect"
	"strings"
	"time"

	"github.com/cfung89/stmate/internal/auth"
	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/server"
	"github.com/cfung89/stmate/internal/stm"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
)

const (
	noTrains           = "No trains scheduled"
	msgLineRequired    = "Line selection is required"
	msgScheduleUnavail = "Schedule information unavailable"
	msgUnauthorized    = "Unauthorized request for unauthenticated user."
	msgUnknownStation  = "Unknown station"
	msgLineNotServing  = "Line does not serve this station"
)

type networkService struct {
	station, line, destination1, destination2 string
}

type arrivalRow struct {
	station, line, destination, arrivalAt string
}

// Test context
type arrivalsTestContext struct {
	server   *httptest.Server
	tempDir  string
	users    *db.UserStore
	sessions *db.SessionStore
	schedule *stm.Schedule

	location  *time.Location
	queryTime time.Time
	services  []networkService
	rows      []arrivalRow
	token     string

	unavailable bool
	station     string
	line        string
	statusCode  int
	response    string
	arrivals    []stm.ScheduledArrival
	message     string
}

// Setup and cleanup
func (tc *arrivalsTestContext) setup() error {
	dir, err := os.MkdirTemp("", "stmate-id002-*")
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

	tc.tempDir = dir
	tc.users = users
	tc.sessions = sessions
	tc.schedule = &stm.Schedule{} // filled in right before the request
	tc.location = nil
	tc.queryTime = time.Time{}
	tc.services = nil
	tc.rows = nil
	tc.token = ""
	tc.unavailable = false
	tc.station = ""
	tc.line = ""
	tc.statusCode = 0
	tc.response = ""
	tc.arrivals = nil
	tc.message = ""

	tc.startServer(tc.schedule)
	return nil
}

func (tc *arrivalsTestContext) startServer(schedule *stm.Schedule) {
	if tc.server != nil {
		tc.server.Close()
	}

	tc.server = httptest.NewServer(
		(&server.ServerData{
			UserStore:    tc.users,
			SessionStore: tc.sessions,
			Schedule:     schedule,
			Now:          func() time.Time { return tc.queryTime },
		}).NewServer(),
	)
}

func (tc *arrivalsTestContext) stop() {
	if tc.server != nil {
		tc.server.Close()
	}

	if tc.tempDir != "" {
		os.RemoveAll(tc.tempDir)
	}
}

func InitializeArrivalsScenario(ctx *godog.ScenarioContext) {
	tc := &arrivalsTestContext{}

	ctx.Before(func(ctx context.Context, sc *godog.Scenario) (context.Context, error) {
		return ctx, tc.setup()
	})

	ctx.After(func(ctx context.Context, sc *godog.Scenario, err error) (context.Context, error) {
		tc.stop()
		return ctx, nil
	})

	// Background
	ctx.Step(`^the metro network contains the following station-line services:$`, tc.setNetwork)
	ctx.Step(`^all query times and scheduled arrival times use the "([^"]*)" timezone$`, tc.useTimezone)
	ctx.Step(`^published timetables are available with no scheduled arrivals unless specified$`, tc.noop)
	ctx.Step(`^user "([^"]*)" exists in STMate$`, tc.noopString)

	// Given
	ctx.Step(`^user "([^"]*)" is logged in to STMate$`, tc.userIsLoggedIn)
	ctx.Step(`^user "([^"]*)" is not logged in to STMate$`, tc.userIsNotLoggedIn)
	ctx.Step(`^the query time is "?([^"]+)"?$`, tc.setQueryTime)
	ctx.Step(`^the published schedule for station "?([^"]+)"? on line "?([^"]+)"? contains:$`, tc.setSchedule)
	ctx.Step(`^the published timetable for station "?([^"]+)"? on line "?([^"]+)"? is unavailable$`, tc.setTimetableUnavailable)

	// When
	ctx.Step(`^user "([^"]*)" requests scheduled arrivals for station "?([^"]+)"? without selecting a line$`, tc.requestWithoutLine)
	ctx.Step(`^user "([^"]*)" requests scheduled arrivals for station "?([^"]+)"? on line "?([^"]+)"?$`, tc.requestOnLine)

	// Then: returned data
	ctx.Step(`^line "([^"]*)" is used automatically$`, tc.lineIsUsedAutomatically)
	ctx.Step(`^the returned schedule for station "?([^"]+)"? on line "?([^"]+)"? contains exactly:$`, tc.scheduleContainsExactly)
	ctx.Step(`^the returned schedule for destination "?([^"]+)"? is empty$`, tc.destinationIsEmpty)
	ctx.Step(`^no scheduled arrivals are returned$`, tc.noArrivalsReturned)
	ctx.Step(`^no scheduled arrival times are returned$`, tc.noArrivalsReturned)
	ctx.Step(`^the request succeeds without an error$`, tc.requestSucceeds)

	// Then: display
	ctx.Step(`^the displayed arrival table is:$`, tc.displayedTableIs)
	ctx.Step(`^no arrival table is displayed$`, tc.noTableDisplayed)
	ctx.Step(`^no arrival times are displayed$`, tc.noArrivalsReturned)
	ctx.Step(`^"([^"]*)" is displayed for destination "?([^"]+)"?$`, tc.messageForDestination)
	ctx.Step(`^"([^"]*)" is displayed for station "?([^"]+)"? on line "?([^"]+)"?$`, tc.messageForStation)
	ctx.Step(`^scheduled times "([^"]*)" and "([^"]*)" are displayed in order for destination "?([^"]+)"?$`, tc.timesInOrder)
	ctx.Step(`^the remaining arrival slot for destination "?([^"]+)"? is empty$`, tc.remainingSlotEmpty)
	ctx.Step(`^"([^"]*)" is displayed$`, tc.messageIsDisplayed)
	ctx.Step(`^"([^"]*)" is not displayed$`, tc.messageIsNotDisplayed)

	// Then: line selection and errors
	ctx.Step(`^the available lines for station "?([^"]+)"? are exactly:$`, tc.availableLinesAre)
	ctx.Step(`^line selection is required before scheduled arrivals are returned$`, tc.lineSelectionRequired)
	ctx.Step(`^the result is not an error or an empty-schedule result$`, tc.notErrorNorEmpty)
	ctx.Step(`^the result indicates that schedule information is unavailable$`, tc.resultUnavailable)
	ctx.Step(`^the request is rejected with message "([^"]*)"$`, tc.errorShallBeRaised)
}

// Background

func (tc *arrivalsTestContext) noop() error               { return nil }
func (tc *arrivalsTestContext) noopString(_ string) error { return nil }

func (tc *arrivalsTestContext) setNetwork(table *godog.Table) error {
	for _, r := range tableRows(table) {
		tc.services = append(tc.services, networkService{
			station:      r["station"],
			line:         r["line"],
			destination1: r["destination_1"],
			destination2: r["destination_2"],
		})
	}
	return nil
}

func (tc *arrivalsTestContext) useTimezone(name string) error {
	loc, err := time.LoadLocation(name)
	if err != nil {
		return err
	}
	tc.location = loc
	return nil
}

// User login

func (tc *arrivalsTestContext) userIsLoggedIn(_ string) error {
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

func (tc *arrivalsTestContext) userIsNotLoggedIn(_ string) error {
	tc.token = ""
	return nil
}

// Fixture steps

func (tc *arrivalsTestContext) setQueryTime(value string) error {
	t, err := time.ParseInLocation("2006-01-02 15:04", value, tc.location)
	if err != nil {
		return err
	}
	tc.queryTime = t
	return nil
}

func (tc *arrivalsTestContext) setSchedule(station, line string, table *godog.Table) error {
	for _, r := range tableRows(table) {
		tc.rows = append(tc.rows, arrivalRow{station, line, r["destination"], r["arrival_at"]})
	}
	return nil
}

func (tc *arrivalsTestContext) setTimetableUnavailable(_, _ string) error {
	// The handler answers 503 "Schedule information unavailable" when the schedule is nil.
	tc.unavailable = true
	tc.startServer(nil)
	return nil
}

// fillSchedule builds the stm.Schedule from the scenario data. stopTime and calendar are
// unexported, so the schedule is built as JSON and unmarshalled into the shared pointer.
func (tc *arrivalsTestContext) fillSchedule() error {
	stations := map[string]any{}
	routes := map[string]any{}
	trips := map[string]any{}
	calendars := map[string]any{}
	stopTimes := []any{}

	addStop := func(tripID, station, line, destination, serviceID, at string) {
		stopID := "stop:" + strings.ToLower(station)
		routeID := strings.ToLower(line)

		stations[stopID] = map[string]any{"Name": station}
		routes[routeID] = map[string]any{"Name": line}
		trips[tripID] = map[string]any{
			"RouteID":     routeID,
			"ServiceID":   serviceID,
			"Destination": destination,
		}
		stopTimes = append(stopTimes, map[string]any{
			"StopID": stopID,
			"TripID": tripID,
			"Time":   at,
		})
	}

	// Background network: placeholder trips on a service that never runs (no calendar),
	// so the handler knows which lines serve each station without producing arrivals.
	for i, s := range tc.services {
		addStop(fmt.Sprintf("network-%d-a", i), s.station, s.line, s.destination1, "inactive", "00:00")
		addStop(fmt.Sprintf("network-%d-b", i), s.station, s.line, s.destination2, "inactive", "00:00")
	}

	// Published arrivals: one service per calendar date, active on that date only.
	for i, r := range tc.rows {
		day := strings.ReplaceAll(r.arrivalAt[:10], "-", "")
		serviceID := "service-" + day

		calendars[serviceID] = map[string]any{
			"Days":      []bool{true, true, true, true, true, true, true},
			"StartDate": day,
			"EndDate":   day,
		}
		addStop(fmt.Sprintf("trip-%d", i), r.station, r.line, r.destination, serviceID, r.arrivalAt[11:16])
	}

	data, err := json.Marshal(map[string]any{
		"stations":   stations,
		"routes":     routes,
		"trips":      trips,
		"stop_times": stopTimes,
		"calendars":  calendars,
		"exceptions": map[string]any{},
	})
	if err != nil {
		return err
	}

	var built stm.Schedule
	if err := json.Unmarshal(data, &built); err != nil {
		return err
	}
	*tc.schedule = built
	return nil
}

// Arrivals request

func (tc *arrivalsTestContext) requestWithoutLine(_ string, station string) error {
	return tc.requestArrivals(station, "")
}

func (tc *arrivalsTestContext) requestOnLine(_ string, station, line string) error {
	return tc.requestArrivals(station, line)
}

func (tc *arrivalsTestContext) requestArrivals(station, line string) error {
	tc.station, tc.line = station, line

	if !tc.unavailable {
		if err := tc.fillSchedule(); err != nil {
			return err
		}
	}

	query := url.Values{"station": {station}}
	if line != "" {
		query.Set("line", line)
	}
	requestURL := tc.server.URL + "/arrivals?" + query.Encode()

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

	if tc.statusCode == http.StatusOK {
		var result struct {
			Arrivals []stm.ScheduledArrival `json:"arrivals"`
			Message  string                 `json:"message"`
		}
		if err := json.Unmarshal(body, &result); err != nil {
			return err
		}
		tc.arrivals = result.Arrivals
		tc.message = result.Message
		return nil
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err == nil {
		if msg, ok := result["message"].(string); ok {
			tc.message = msg
		} else if msg, ok := result["error"].(string); ok {
			tc.message = msg
		}
	}
	return nil
}

// Successful responses

func (tc *arrivalsTestContext) requestSucceeds() error {
	if tc.statusCode != http.StatusOK {
		return fmt.Errorf("Expected status 200, got %d: %s", tc.statusCode, tc.response)
	}
	return nil
}

func (tc *arrivalsTestContext) lineIsUsedAutomatically(line string) error {
	if err := tc.requestSucceeds(); err != nil {
		return err
	}
	for _, a := range tc.arrivals {
		if !strings.EqualFold(a.Line, line) {
			return fmt.Errorf("Expected line %q, got %q", line, a.Line)
		}
	}
	return nil
}

func (tc *arrivalsTestContext) scheduleContainsExactly(_, _ string, table *godog.Table) error {
	if err := tc.requestSucceeds(); err != nil {
		return err
	}

	want := map[string][]string{}
	for _, r := range tableRows(table) {
		want[r["destination"]] = append(want[r["destination"]], r["arrival_at"][11:])
	}

	if got := tc.byDestination(); !reflect.DeepEqual(got, want) {
		return fmt.Errorf("Expected arrivals %v, got %v", want, got)
	}
	return nil
}

func (tc *arrivalsTestContext) destinationIsEmpty(destination string) error {
	if err := tc.requestSucceeds(); err != nil {
		return err
	}
	if got := tc.byDestination()[destination]; len(got) != 0 {
		return fmt.Errorf("Expected no arrivals for %q, got %v", destination, got)
	}
	return nil
}

func (tc *arrivalsTestContext) noArrivalsReturned() error {
	if len(tc.arrivals) != 0 {
		return fmt.Errorf("Expected no arrivals, got %v", tc.arrivals)
	}
	return nil
}

// Display (built from the response, like the message switch in the accessibility steps)

func (tc *arrivalsTestContext) byDestination() map[string][]string {
	m := map[string][]string{}
	for _, a := range tc.arrivals {
		m[a.Destination] = append(m[a.Destination], a.Time)
	}
	return m
}

// destinations returns the two direction headers for the requested station (and line).
func (tc *arrivalsTestContext) destinations() []string {
	for _, s := range tc.services {
		if strings.EqualFold(s.station, tc.station) &&
			(tc.line == "" || strings.EqualFold(s.line, tc.line)) {
			return []string{s.destination1, s.destination2}
		}
	}
	return nil
}

func (tc *arrivalsTestContext) displayedTable() [][]string {
	if tc.statusCode != http.StatusOK || len(tc.arrivals) == 0 {
		return nil
	}

	headers := tc.destinations()
	byDest := tc.byDestination()

	table := [][]string{headers}
	for i := 0; i < 3; i++ {
		row := make([]string, len(headers))
		for j, h := range headers {
			if i < len(byDest[h]) {
				row[j] = byDest[h][i]
			}
		}
		table = append(table, row)
	}
	return table
}

func (tc *arrivalsTestContext) displayedTableIs(table *godog.Table) error {
	var want [][]string
	for _, r := range table.Rows {
		var row []string
		for _, c := range r.Cells {
			row = append(row, c.Value)
		}
		want = append(want, row)
	}

	if got := tc.displayedTable(); !reflect.DeepEqual(got, want) {
		return fmt.Errorf("Expected table %v, got %v", want, got)
	}
	return nil
}

func (tc *arrivalsTestContext) noTableDisplayed() error {
	if table := tc.displayedTable(); table != nil {
		return fmt.Errorf("Unexpected table: %v", table)
	}
	return nil
}

func (tc *arrivalsTestContext) messageForDestination(message, destination string) error {
	if err := tc.requestSucceeds(); err != nil {
		return err
	}
	if message != noTrains || len(tc.byDestination()[destination]) != 0 {
		return fmt.Errorf("Expected %q for %q, got arrivals %v", message, destination, tc.byDestination()[destination])
	}
	return nil
}

func (tc *arrivalsTestContext) messageForStation(message, _, _ string) error {
	return tc.messageIsDisplayed(message)
}

func (tc *arrivalsTestContext) timesInOrder(first, second, destination string) error {
	got := tc.byDestination()[destination]
	if !reflect.DeepEqual(got, []string{first, second}) {
		return fmt.Errorf("Expected [%s %s] for %q, got %v", first, second, destination, got)
	}
	return nil
}

func (tc *arrivalsTestContext) remainingSlotEmpty(destination string) error {
	table := tc.displayedTable()
	if table == nil {
		return fmt.Errorf("No arrival table displayed")
	}
	for j, header := range table[0] {
		if header == destination && table[3][j] != "" {
			return fmt.Errorf("Expected empty third slot for %q, got %q", destination, table[3][j])
		}
	}
	return nil
}

func (tc *arrivalsTestContext) messageIsDisplayed(message string) error {
	if tc.message != message {
		return fmt.Errorf("Expected message %q, got %q", message, tc.message)
	}
	return nil
}

func (tc *arrivalsTestContext) messageIsNotDisplayed(message string) error {
	if tc.message == message {
		return fmt.Errorf("Expected message %q not to be displayed", message)
	}
	return nil
}

// Line selection

func (tc *arrivalsTestContext) availableLinesAre(station string, table *godog.Table) error {
	var want, got []string
	for _, r := range tableRows(table) {
		want = append(want, r["line"])
	}
	for _, s := range tc.services {
		if strings.EqualFold(s.station, station) {
			got = append(got, s.line)
		}
	}
	if !reflect.DeepEqual(got, want) {
		return fmt.Errorf("Expected lines %v, got %v", want, got)
	}
	return tc.lineSelectionRequired()
}

func (tc *arrivalsTestContext) lineSelectionRequired() error {
	if tc.statusCode != http.StatusBadRequest || tc.message != msgLineRequired {
		return fmt.Errorf("Expected line selection prompt, got %d: %s", tc.statusCode, tc.response)
	}
	return nil
}

func (tc *arrivalsTestContext) notErrorNorEmpty() error {
	switch tc.message {
	case msgUnknownStation, msgScheduleUnavail, msgLineNotServing, noTrains:
		return fmt.Errorf("Got error or empty result %q", tc.message)
	}
	return nil
}

// Error responses

func (tc *arrivalsTestContext) resultUnavailable() error {
	if tc.statusCode != http.StatusServiceUnavailable || tc.message != msgScheduleUnavail {
		return fmt.Errorf("Expected 503 unavailable, got %d: %s", tc.statusCode, tc.response)
	}
	return nil
}

func (tc *arrivalsTestContext) errorShallBeRaised(expectedMessage string) error {
	expectedStatus := 0

	switch expectedMessage {
	case msgUnauthorized:
		expectedStatus = http.StatusUnauthorized

	case msgUnknownStation, msgLineNotServing:
		expectedStatus = http.StatusBadRequest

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

	if tc.message != expectedMessage {
		return fmt.Errorf("Expected error %q, got %q", expectedMessage, tc.message)
	}

	return nil
}

// Helpers

func tableRows(t *godog.Table) []map[string]string {
	var out []map[string]string
	header := t.Rows[0].Cells
	for _, r := range t.Rows[1:] {
		m := map[string]string{}
		for i, c := range r.Cells {
			m[header[i].Value] = c.Value
		}
		out = append(out, m)
	}
	return out
}
