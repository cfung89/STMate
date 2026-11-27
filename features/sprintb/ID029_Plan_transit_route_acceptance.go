package sprintb

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/model"
	"github.com/cfung89/stmate/internal/server"
	"github.com/cfung89/stmate/internal/stm"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
)

type routeTestContext struct {
	account  *testContext
	routes   *db.RouteStore
	userID   uuid.UUID
	routeIDs map[string]uuid.UUID
	before   []byte
}

func InitializePlanTransitRouteScenario(scenario *godog.ScenarioContext) {
	tc := &routeTestContext{account: &testContext{}}
	scenario.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		return ctx, tc.setup()
	})
	scenario.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		tc.account.stop()
		return ctx, nil
	})
	scenario.Step(`^the following registered users exist in the STMate system:$`, tc.registeredUsersExist)
	scenario.Step(`^user "([^"]*)" is logged in to STMate$`, tc.account.userIsLoggedIn)
	scenario.Step(`^user is not logged in to STMate$`, tc.account.userIsNotLoggedIn)
	scenario.Step(`^user "[^"]*" has no saved transit routes$`, tc.noSavedRoutes)
	scenario.Step(`^user "[^"]*" has the following saved transit routes:$`, tc.savedRoutesExist)
	scenario.Step(`^user(?: "[^"]*")? creates a transit route with origin "?(.*?)"? and destination "?(.*?)"?$`, tc.createRoute)
	scenario.Step(`^the system succeeds with message "([^"]*)"$`, tc.account.systemSucceedsWithMessage)
	scenario.Step(`^the error "?(.*?)"? shall be raised$`, tc.errorShallBeRaised)
	scenario.Step(`^the user's saved transit routes are:$`, tc.savedRoutesAre)
	scenario.Step(`^no new transit route is created$`, tc.routesAreUnchanged)
	scenario.Step(`^the user's saved transit routes remain unchanged$`, tc.routesAreUnchanged)
}

func (tc *routeTestContext) setup() error {
	if err := tc.account.setup(); err != nil {
		return err
	}
	var err error
	tc.routes, err = db.NewRouteStore(filepath.Join(tc.account.tempDir, "routes.json"))
	if err != nil {
		return err
	}
	schedule := &stm.Schedule{Stations: make(map[string]stm.Station)}
	for _, name := range []string{"Stop A", "Stop B", "Stop C", "Stop D"} {
		schedule.Stations[name] = stm.Station{Name: name}
	}
	tc.account.server.Close()
	tc.account.server = httptest.NewServer((&server.ServerData{
		UserStore: tc.account.userStore, SessionStore: tc.account.sessionStore,
		RouteStore: tc.routes, Schedule: schedule,
	}).NewServer())
	tc.routeIDs = make(map[string]uuid.UUID)
	return nil
}

func (tc *routeTestContext) registeredUsersExist(table *godog.Table) error {
	if err := tc.account.registeredUsersExist(table); err != nil {
		return err
	}
	user, exists := tc.account.userStore.GetByEmail(table.Rows[1].Cells[1].Value)
	if !exists {
		return fmt.Errorf("registered user not found")
	}
	tc.userID = user.ID
	return nil
}

func (tc *routeTestContext) noSavedRoutes() error {
	if len(tc.routes.GetByUserID(tc.userID)) != 0 {
		return fmt.Errorf("expected no saved routes")
	}
	return nil
}

func (tc *routeTestContext) savedRoutesExist(table *godog.Table) error {
	for _, row := range table.Rows[1:] {
		route := model.NewRoute(tc.userID, row.Cells[1].Value, row.Cells[2].Value)
		if err := tc.routes.Add(*route); err != nil {
			return err
		}
		tc.routeIDs[row.Cells[0].Value] = route.ID
	}
	return nil
}

func (tc *routeTestContext) createRoute(origin, destination string) error {
	var err error
	tc.before, err = json.Marshal(tc.routes.GetByUserID(tc.userID))
	if err != nil {
		return err
	}
	body, err := json.Marshal(map[string]string{"origin": origin, "destination": destination})
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, tc.account.server.URL+"/api/routes", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if tc.account.token != "" {
		req.Header.Set("Authorization", "Bearer "+tc.account.token)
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
	tc.account.statusCode = resp.StatusCode
	tc.account.contentType = resp.Header.Get("Content-Type")
	tc.account.response = string(response)
	return nil
}

func (tc *routeTestContext) errorShallBeRaised(message string) error {
	expected := http.StatusBadRequest
	if tc.account.token == "" {
		expected = http.StatusUnauthorized
	}
	if tc.account.statusCode != expected {
		return fmt.Errorf("expected status %d, got %d: %s", expected, tc.account.statusCode, tc.account.response)
	}
	return tc.account.errorShallBeRaised(message)
}

func (tc *routeTestContext) savedRoutesAre(table *godog.Table) error {
	saved, err := db.NewRouteStore(filepath.Join(tc.account.tempDir, "routes.json"))
	if err != nil {
		return err
	}
	for _, store := range []*db.RouteStore{tc.routes, saved} {
		routes := store.GetByUserID(tc.userID)
		if len(routes) != len(table.Rows)-1 {
			return fmt.Errorf("expected %d saved routes, got %d", len(table.Rows)-1, len(routes))
		}
		for i, route := range routes {
			row := table.Rows[i+1]
			label := row.Cells[0].Value
			if id, exists := tc.routeIDs[label]; exists && id != route.ID {
				return fmt.Errorf("route %s changed ID", label)
			}
			tc.routeIDs[label] = route.ID
			if route.ID == uuid.Nil || route.Origin != row.Cells[1].Value || route.Destination != row.Cells[2].Value {
				return fmt.Errorf("unexpected saved route %s: %+v", label, route)
			}
		}
	}
	return nil
}

func (tc *routeTestContext) routesAreUnchanged() error {
	saved, err := db.NewRouteStore(filepath.Join(tc.account.tempDir, "routes.json"))
	if err != nil {
		return err
	}
	for _, store := range []*db.RouteStore{tc.routes, saved} {
		routes, err := json.Marshal(store.GetByUserID(tc.userID))
		if err != nil {
			return err
		}
		if !bytes.Equal(routes, tc.before) {
			return fmt.Errorf("failed request changed saved routes")
		}
	}
	return nil
}
