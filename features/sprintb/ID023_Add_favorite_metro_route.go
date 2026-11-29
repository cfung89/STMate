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
	"strconv"
	"strings"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/server"
	"github.com/cfung89/stmate/internal/stm"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
)

// ---------------------------------------------------------------------------
// One assumption remains: RouteStore.GetByID (see addFavListFavorites).
// ---------------------------------------------------------------------------

// Route registered in internal/server/server.go:
//
//	POST /api/routes/favorites (behind RequireLogin)
const addFavPath = "/api/routes/favorites"

// Schedule fixture. stm.Schedule's inner types are unexported, so (like the
// ID002 steps) it is built as JSON and unmarshalled. Every station used in the
// feature gets one placeholder trip on a service that never runs: the stations
// exist for lookup, but no arrivals are produced.
var addFavStations = []string{
	"Radisson", "Jean-Talon", "Beaubien", "Bonaventure", "McGill",
	"Outremont", "Monk", "Frontenac", "Pie-IX",
}

func addFavNewSchedule() (*stm.Schedule, error) {
	stations := map[string]any{}
	trips := map[string]any{}
	stopTimes := []any{}

	for i, name := range addFavStations {
		stopID := "stop:" + strings.ToLower(name)
		tripID := fmt.Sprintf("addfav-trip-%d", i)

		stations[stopID] = map[string]any{"Name": name}
		trips[tripID] = map[string]any{
			"RouteID":     "addfav-line",
			"ServiceID":   "inactive",
			"Destination": "Terminus",
		}
		stopTimes = append(stopTimes, map[string]any{
			"StopID": stopID,
			"TripID": tripID,
			"Time":   "00:00",
		})
	}

	data, err := json.Marshal(map[string]any{
		"stations":   stations,
		"routes":     map[string]any{"addfav-line": map[string]any{"Name": "Test Line"}},
		"trips":      trips,
		"stop_times": stopTimes,
		"calendars":  map[string]any{},
		"exceptions": map[string]any{},
	})
	if err != nil {
		return nil, err
	}

	var schedule stm.Schedule
	if err := json.Unmarshal(data, &schedule); err != nil {
		return nil, fmt.Errorf("building test schedule: %w", err)
	}
	return &schedule, nil
}

// addFavListFavorites returns the user's favorites in stored order.
//
// Favorites are kept as a list of route IDs (user.Favourites), and route IDs
// are generated (not 1, 2, 3), so the feature file's route_id is interpreted
// as the 1-based position in that list.
//
// ASSUMPTION: db.RouteStore has a lookup by ID shaped like
//
//	func (s *RouteStore) GetByID(id <route ID type>) (model.Route, bool)
//
// If it is named differently, change only the routes.GetByID line below.
func addFavListFavorites(users *db.UserStore, routes *db.RouteStore, userID uuid.UUID) ([]addFavRouteRow, error) {
	user, ok := users.GetByID(userID)
	if !ok {
		return nil, fmt.Errorf("user %s not found", userID)
	}
	rows := make([]addFavRouteRow, 0, len(user.Favourites))
	for i, routeID := range user.Favourites {
		route, found := routes.GetByID(routeID)
		if !found {
			return nil, fmt.Errorf("favorite route %v is missing from the route store", routeID)
		}
		rows = append(rows, addFavRouteRow{
			ID:          i + 1,
			Origin:      route.Origin,
			Destination: route.Destination,
		})
	}
	return rows, nil
}

// ---------------------------------------------------------------------------
// Scenario state
// ---------------------------------------------------------------------------

type addFavRouteRow struct {
	ID          int
	Origin      string
	Destination string
}

type addFavRouteCtx struct {
	server       *httptest.Server
	tempDir      string
	userStore    *db.UserStore
	sessionStore *db.SessionStore
	routeStore   *db.RouteStore

	userIDs map[string]uuid.UUID // name -> user ID
	token   string               // bearer token of the logged-in user ("" = not logged in)
	current string               // name of the logged-in user

	snapshot []addFavRouteRow

	statusCode int
	response   string
}

const addFavPassword = "Passw0rd!2024"

func (s *addFavRouteCtx) setup() error {
	dir, err := os.MkdirTemp("", "stmate-id-023-*")
	if err != nil {
		return err
	}
	s.tempDir = dir

	if s.userStore, err = db.NewUserStore(filepath.Join(dir, "users.json")); err != nil {
		return fmt.Errorf("user store: %w", err)
	}
	if s.sessionStore, err = db.NewSessionStore(filepath.Join(dir, "sessions.json")); err != nil {
		return fmt.Errorf("session store: %w", err)
	}
	// ASSUMPTION: NewRouteStore takes a file path like the other stores.
	if s.routeStore, err = db.NewRouteStore(filepath.Join(dir, "routes.json")); err != nil {
		return fmt.Errorf("route store: %w", err)
	}
	schedule, err := addFavNewSchedule()
	if err != nil {
		return err
	}

	data := &server.ServerData{
		UserStore:    s.userStore,
		SessionStore: s.sessionStore,
		Schedule:     schedule,
		RouteStore:   s.routeStore,
	}
	s.server = httptest.NewServer(data.NewServer())

	s.userIDs = map[string]uuid.UUID{}
	s.token, s.current = "", ""
	s.snapshot = nil
	s.statusCode, s.response = 0, ""
	return nil
}

func (s *addFavRouteCtx) teardown() {
	if s.server != nil {
		s.server.Close()
		s.server = nil
	}
	if s.tempDir != "" {
		_ = os.RemoveAll(s.tempDir)
		s.tempDir = ""
	}
}

// ---------------------------------------------------------------------------
// HTTP helpers
// ---------------------------------------------------------------------------

func (s *addFavRouteCtx) do(method, path string, body any, bearer string) (int, []byte, error) {
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, s.server.URL+path, reader)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	out, err := io.ReadAll(resp.Body)
	return resp.StatusCode, out, err
}

func addFavEmail(name string) string { return strings.ToLower(name) + "@example.com" }

// ---------------------------------------------------------------------------
// Givens
// ---------------------------------------------------------------------------

func (s *addFavRouteCtx) userIsLoggedIn(name string) error {
	if _, exists := s.userIDs[name]; !exists {
		status, body, err := s.do(http.MethodPost, "/register", map[string]string{
			"name": name, "email": addFavEmail(name), "password": addFavPassword,
		}, "")
		if err != nil {
			return err
		}
		if status != http.StatusCreated {
			return fmt.Errorf("registering %q failed: HTTP %d %s", name, status, body)
		}
		user, ok := s.userStore.GetByEmail(addFavEmail(name))
		if !ok {
			return fmt.Errorf("registered user %q not found in store", name)
		}
		s.userIDs[name] = user.ID
	}

	status, body, err := s.do(http.MethodPost, "/login", map[string]string{
		"email": addFavEmail(name), "password": addFavPassword,
	}, "")
	if err != nil {
		return err
	}
	if status != http.StatusOK {
		return fmt.Errorf("login for %q failed: HTTP %d %s", name, status, body)
	}
	var res map[string]string
	if err := json.Unmarshal(body, &res); err != nil || res["token"] == "" {
		return fmt.Errorf("login for %q returned no token: %s", name, body)
	}
	s.token, s.current = res["token"], name
	return nil
}

func (s *addFavRouteCtx) userIsNotLoggedIn() error {
	s.token, s.current = "", ""
	return nil
}

func (s *addFavRouteCtx) userHasNoFavorites(name string) error {
	return s.seedFavorites(name, nil)
}

func (s *addFavRouteCtx) userHasFavorites(name string, table *godog.Table) error {
	rows, err := addFavParseTable(table)
	if err != nil {
		return err
	}
	return s.seedFavorites(name, rows)
}

func (s *addFavRouteCtx) seedFavorites(name string, rows []addFavRouteRow) error {
	id, ok := s.userIDs[name]
	if !ok {
		return fmt.Errorf("user %q does not exist; log them in first", name)
	}
	for _, r := range rows {
		if err := s.userStore.AddFavoriteRoute(s.routeStore, id, r.Origin, r.Destination); err != nil {
			return fmt.Errorf("seeding %s -> %s: %w", r.Origin, r.Destination, err)
		}
	}
	got, err := addFavListFavorites(s.userStore, s.routeStore, id)
	if err != nil {
		return err
	}
	// Confirms the store assigned the same route_ids the Given table declares.
	if err := addFavCompare(rows, got); err != nil {
		return fmt.Errorf("seeded favorites do not match the Given table: %w", err)
	}
	s.snapshot = got
	return nil
}

// ---------------------------------------------------------------------------
// When
// ---------------------------------------------------------------------------

func (s *addFavRouteCtx) userAddsFavoriteNamed(name, origin, destination string) error {
	if s.current != name {
		return fmt.Errorf("user %q is not the logged-in user (%q)", name, s.current)
	}
	return s.postFavorite(origin, destination)
}

func (s *addFavRouteCtx) userAddsFavorite(origin, destination string) error {
	return s.postFavorite(origin, destination)
}

func (s *addFavRouteCtx) postFavorite(origin, destination string) error {
	status, body, err := s.do(http.MethodPost, addFavPath, map[string]string{
		"origin": origin, "destination": destination,
	}, s.token)
	if err != nil {
		return err
	}
	s.statusCode = status
	s.response = strings.TrimSpace(string(body)) // http.Error appends "\n"
	return nil
}

// ---------------------------------------------------------------------------
// Then
// ---------------------------------------------------------------------------

func (s *addFavRouteCtx) systemSucceedsWithMessage(msg string) error {
	if s.statusCode != http.StatusOK {
		return fmt.Errorf("expected HTTP 200, got %d: %q", s.statusCode, s.response)
	}
	if s.response != msg {
		return fmt.Errorf("expected message %q, got %q", msg, s.response)
	}
	return nil
}

func (s *addFavRouteCtx) errorShallBeRaised(msg string) error {
	if s.statusCode < 400 {
		return fmt.Errorf("expected an error but got HTTP %d: %q", s.statusCode, s.response)
	}
	if s.response != msg {
		return fmt.Errorf("expected error %q, got %q (HTTP %d)", msg, s.response, s.statusCode)
	}
	return nil
}

func (s *addFavRouteCtx) updatedFavoritesAre(table *godog.Table) error {
	want, err := addFavParseTable(table)
	if err != nil {
		return err
	}
	got, err := addFavListFavorites(s.userStore, s.routeStore, s.userIDs[s.current])
	if err != nil {
		return err
	}
	return addFavCompare(want, got)
}

func (s *addFavRouteCtx) favoritesRemainUnchanged() error {
	id, ok := s.userIDs[s.current]
	if !ok {
		return fmt.Errorf("no logged-in user to check")
	}
	got, err := addFavListFavorites(s.userStore, s.routeStore, id)
	if err != nil {
		return err
	}
	return addFavCompare(s.snapshot, got)
}

// ---------------------------------------------------------------------------
// Table helpers
// ---------------------------------------------------------------------------

func addFavParseTable(table *godog.Table) ([]addFavRouteRow, error) {
	if table == nil || len(table.Rows) < 2 {
		return nil, nil
	}
	col := map[string]int{}
	for i, c := range table.Rows[0].Cells {
		col[c.Value] = i
	}
	for _, name := range []string{"route_id", "origin", "destination"} {
		if _, ok := col[name]; !ok {
			return nil, fmt.Errorf("table is missing column %q", name)
		}
	}
	var out []addFavRouteRow
	for _, row := range table.Rows[1:] {
		id, err := strconv.Atoi(row.Cells[col["route_id"]].Value)
		if err != nil {
			return nil, fmt.Errorf("invalid route_id: %w", err)
		}
		out = append(out, addFavRouteRow{
			ID:          id,
			Origin:      row.Cells[col["origin"]].Value,
			Destination: row.Cells[col["destination"]].Value,
		})
	}
	return out, nil
}

func addFavCompare(want, got []addFavRouteRow) error {
	if len(want) != len(got) {
		return fmt.Errorf("expected %d favorite routes, got %d\nwant: %+v\ngot:  %+v", len(want), len(got), want, got)
	}
	for i := range want {
		if want[i] != got[i] {
			return fmt.Errorf("favorite route #%d differs: want %+v, got %+v", i, want[i], got[i])
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// Wiring
// ---------------------------------------------------------------------------

func InitializeAddFavoriteMetroRouteScenario(sc *godog.ScenarioContext) {
	s := &addFavRouteCtx{}

	sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		return ctx, s.setup()
	})
	sc.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		s.teardown()
		return ctx, nil
	})

	// Givens
	sc.Step(`^user "([^"]*)" is logged in to STMate$`, s.userIsLoggedIn)
	sc.Step(`^user is not logged in to STMate$`, s.userIsNotLoggedIn)
	sc.Step(`^user "([^"]*)" has no favorite metro routes$`, s.userHasNoFavorites)
	sc.Step(`^user "([^"]*)" has the following favorite metro routes:$`, s.userHasFavorites)

	// Whens
	sc.Step(`^user "([^"]*)" adds the favorite metro route with origin "([^"]*)" and destination "([^"]*)"$`, s.userAddsFavoriteNamed)
	sc.Step(`^user adds the favorite metro route with origin "([^"]*)" and destination "([^"]*)"$`, s.userAddsFavorite)

	// Thens
	sc.Step(`^the system succeeds with message "([^"]*)"$`, s.systemSucceedsWithMessage)
	sc.Step(`^the error "([^"]*)" shall be raised$`, s.errorShallBeRaised)
	sc.Step(`^the updated favorite metro routes are:$`, s.updatedFavoritesAre)
	sc.Step(`^the user's favorite metro lines remain unchanged$`, s.favoritesRemainUnchanged)
}
