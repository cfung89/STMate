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
	"github.com/cfung89/stmate/internal/stm"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
)

type removeFavoriteRouteContext struct {
	server       *httptest.Server
	tempDir      string
	userStore    *db.UserStore
	sessionStore *db.SessionStore
	routeStore   *db.RouteStore
	userIDs      map[string]uuid.UUID
	token        string
	current      string
	snapshot     []removeFavoriteRouteRow
	statusCode   int
	response     string
}

type removeFavoriteRouteRow struct {
	Origin      string
	Destination string
}

const removeFavoritePassword = "Passw0rd!2024"

func InitializeRemoveFavoriteMetroRouteScenario(sc *godog.ScenarioContext) {
	s := &removeFavoriteRouteContext{}

	sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		return ctx, s.setup()
	})
	sc.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		s.teardown()
		return ctx, nil
	})

	sc.Step(`^user "([^"]*)" is logged in to STMate$`, s.userIsLoggedIn)
	sc.Step(`^user is not logged in to STMate$`, s.userIsNotLoggedIn)
	sc.Step(`^user "([^"]*)" has the following favorite metro routes:$`, s.userHasFavorites)
	sc.Step(`^user "([^"]*)" removes the favorite metro route with origin "([^"]*)" and destination "([^"]*)"$`, s.userRemovesFavorite)
	sc.Step(`^user removes the favorite metro route with origin "([^"]*)" and destination "([^"]*)"$`, s.unauthenticatedUserRemovesFavorite)
	sc.Step(`^the system succeeds with message "([^"]*)"$`, s.systemSucceedsWithMessage)
	sc.Step(`^the error "([^"]*)" shall be raised$`, s.errorShallBeRaised)
	sc.Step(`^the user's favorite metro routes are empty$`, s.favoritesAreEmpty)
	sc.Step(`^the remaining favorite metro routes are:$`, s.remainingFavoritesAre)
	sc.Step(`^the user's favorite metro routes remain unchanged$`, s.favoritesRemainUnchanged)
}

func (s *removeFavoriteRouteContext) setup() error {
	dir, err := os.MkdirTemp("", "stmate-id024-*")
	if err != nil {
		return err
	}
	s.tempDir = dir
	s.userStore, err = db.NewUserStore(filepath.Join(dir, "users.json"))
	if err != nil {
		return err
	}
	s.sessionStore, err = db.NewSessionStore(filepath.Join(dir, "sessions.json"))
	if err != nil {
		return err
	}
	s.routeStore, err = db.NewRouteStore(filepath.Join(dir, "routes.json"))
	if err != nil {
		return err
	}

	schedule := &stm.Schedule{Stations: make(map[string]stm.Station)}
	for _, name := range []string{"Radisson", "Jean-Talon", "Beaubien", "Bonaventure", "McGill", "Outremont"} {
		schedule.Stations[name] = stm.Station{Name: name}
	}
	s.server = httptest.NewServer((&server.ServerData{
		UserStore: s.userStore, SessionStore: s.sessionStore,
		RouteStore: s.routeStore, Schedule: schedule,
	}).NewServer())

	s.userIDs = make(map[string]uuid.UUID)
	s.token, s.current = "", ""
	s.snapshot = nil
	s.statusCode, s.response = 0, ""
	return nil
}

func (s *removeFavoriteRouteContext) teardown() {
	if s.server != nil {
		s.server.Close()
		s.server = nil
	}
	if s.tempDir != "" {
		_ = os.RemoveAll(s.tempDir)
		s.tempDir = ""
	}
}

func (s *removeFavoriteRouteContext) do(method, path string, body any) (int, []byte, error) {
	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		reader = bytes.NewReader(payload)
	}
	req, err := http.NewRequest(method, s.server.URL+path, reader)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if s.token != "" {
		req.Header.Set("Authorization", "Bearer "+s.token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	out, err := io.ReadAll(resp.Body)
	return resp.StatusCode, out, err
}

func removeFavoriteEmail(name string) string {
	return strings.ToLower(name) + "@example.com"
}

func (s *removeFavoriteRouteContext) userIsLoggedIn(name string) error {
	if _, exists := s.userIDs[name]; !exists {
		status, body, err := s.do(http.MethodPost, "/register", map[string]string{
			"name": name, "email": removeFavoriteEmail(name), "password": removeFavoritePassword,
		})
		if err != nil {
			return err
		}
		if status != http.StatusCreated {
			return fmt.Errorf("registering %q failed: HTTP %d %s", name, status, body)
		}
		user, ok := s.userStore.GetByEmail(removeFavoriteEmail(name))
		if !ok {
			return fmt.Errorf("registered user %q not found", name)
		}
		s.userIDs[name] = user.ID
	}

	status, body, err := s.do(http.MethodPost, "/login", map[string]string{
		"email": removeFavoriteEmail(name), "password": removeFavoritePassword,
	})
	if err != nil {
		return err
	}
	if status != http.StatusOK {
		return fmt.Errorf("login for %q failed: HTTP %d %s", name, status, body)
	}
	var response map[string]string
	if err := json.Unmarshal(body, &response); err != nil || response["token"] == "" {
		return fmt.Errorf("login for %q returned no token: %s", name, body)
	}
	s.token, s.current = response["token"], name
	return nil
}

func (s *removeFavoriteRouteContext) userIsNotLoggedIn() error {
	s.token, s.current = "", ""
	return nil
}

func (s *removeFavoriteRouteContext) userHasFavorites(name string, table *godog.Table) error {
	id, ok := s.userIDs[name]
	if !ok {
		return fmt.Errorf("user %q is not logged in", name)
	}
	rows, err := removeFavoriteParseTable(table)
	if err != nil {
		return err
	}
	for _, row := range rows {
		if err := s.userStore.AddFavoriteRoute(s.routeStore, id, row.Origin, row.Destination); err != nil {
			return fmt.Errorf("seeding favorite %s -> %s: %w", row.Origin, row.Destination, err)
		}
	}
	s.snapshot, err = s.listFavorites(id)
	return err
}

func (s *removeFavoriteRouteContext) userRemovesFavorite(name, origin, destination string) error {
	if s.current != name {
		return fmt.Errorf("user %q is not the logged-in user (%q)", name, s.current)
	}
	return s.removeFavorite(origin, destination)
}

func (s *removeFavoriteRouteContext) unauthenticatedUserRemovesFavorite(origin, destination string) error {
	return s.removeFavorite(origin, destination)
}

func (s *removeFavoriteRouteContext) removeFavorite(origin, destination string) error {
	status, body, err := s.do(http.MethodDelete, "/api/routes/favorites", map[string]string{
		"origin": origin, "destination": destination,
	})
	if err != nil {
		return err
	}
	s.statusCode = status
	s.response = strings.TrimSpace(string(body))
	return nil
}

func (s *removeFavoriteRouteContext) systemSucceedsWithMessage(message string) error {
	if s.statusCode != http.StatusOK {
		return fmt.Errorf("expected HTTP 200, got %d: %q", s.statusCode, s.response)
	}
	if s.response != message {
		return fmt.Errorf("expected message %q, got %q", message, s.response)
	}
	return nil
}

func (s *removeFavoriteRouteContext) errorShallBeRaised(message string) error {
	expected := http.StatusBadRequest
	if message == "Unauthorized request for unauthenticated user." {
		expected = http.StatusUnauthorized
	} else if message == "This metro route is not in your favorites." {
		expected = http.StatusNotFound
	}
	if s.statusCode != expected {
		return fmt.Errorf("expected HTTP %d, got %d: %q", expected, s.statusCode, s.response)
	}
	if s.response != message {
		return fmt.Errorf("expected error %q, got %q", message, s.response)
	}
	return nil
}

func (s *removeFavoriteRouteContext) favoritesAreEmpty() error {
	got, err := s.listFavorites(s.userIDs[s.current])
	if err != nil {
		return err
	}
	if len(got) != 0 {
		return fmt.Errorf("expected no favorite routes, got %+v", got)
	}
	return nil
}

func (s *removeFavoriteRouteContext) remainingFavoritesAre(table *godog.Table) error {
	want, err := removeFavoriteParseTable(table)
	if err != nil {
		return err
	}
	got, err := s.listFavorites(s.userIDs[s.current])
	if err != nil {
		return err
	}
	return removeFavoriteCompare(want, got)
}

func (s *removeFavoriteRouteContext) favoritesRemainUnchanged() error {
	got, err := s.listFavorites(s.userIDs[s.current])
	if err != nil {
		return err
	}
	return removeFavoriteCompare(s.snapshot, got)
}

func (s *removeFavoriteRouteContext) listFavorites(userID uuid.UUID) ([]removeFavoriteRouteRow, error) {
	user, ok := s.userStore.GetByID(userID)
	if !ok {
		return nil, fmt.Errorf("user %s not found", userID)
	}
	rows := make([]removeFavoriteRouteRow, 0, len(user.Favourites))
	for _, routeID := range user.Favourites {
		route, ok := s.routeStore.GetByID(routeID)
		if !ok {
			return nil, fmt.Errorf("favorite route %s not found", routeID)
		}
		rows = append(rows, removeFavoriteRouteRow{Origin: route.Origin, Destination: route.Destination})
	}
	return rows, nil
}

func removeFavoriteParseTable(table *godog.Table) ([]removeFavoriteRouteRow, error) {
	rows := make([]removeFavoriteRouteRow, 0, len(table.Rows)-1)
	for _, row := range table.Rows[1:] {
		rows = append(rows, removeFavoriteRouteRow{
			Origin: row.Cells[1].Value, Destination: row.Cells[2].Value,
		})
	}
	return rows, nil
}

func removeFavoriteCompare(want, got []removeFavoriteRouteRow) error {
	if len(want) != len(got) {
		return fmt.Errorf("expected %d favorite routes, got %d", len(want), len(got))
	}
	for i := range want {
		if want[i] != got[i] {
			return fmt.Errorf("favorite route %d differs: want %+v, got %+v", i+1, want[i], got[i])
		}
	}
	return nil
}
