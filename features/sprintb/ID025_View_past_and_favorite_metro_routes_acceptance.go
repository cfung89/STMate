package sprintb

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/cfung89/stmate/internal/handlers"
	"github.com/cfung89/stmate/internal/model"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
)

type viewRoutesTestContext struct {
	*routeTestContext
	routeNumber int
	viewedRoute *model.Route
}

func InitializeViewPastAndFavoriteRoutesScenario(scenario *godog.ScenarioContext) {
	tc := &viewRoutesTestContext{routeTestContext: &routeTestContext{account: &testContext{}}}
	scenario.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		return ctx, tc.routeTestContext.setup()
	})
	scenario.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		tc.account.stop()
		return ctx, nil
	})

	scenario.Step(`^the following registered users exist in the STMate system:$`, tc.registeredUsersExist)
	scenario.Step(`^user "([^"]*)" is logged in to STMate$`, tc.account.userIsLoggedIn)
	scenario.Step(`^user is not logged in to STMate$`, tc.account.userIsNotLoggedIn)
	scenario.Step(`^user "([^"]*)" has the following route planning history:$`, tc.userHasRouteHistory)
	scenario.Step(`^user "([^"]*)" has an empty route history$`, tc.noSavedRoutes)
	scenario.Step(`^user "([^"]*)" has the following favorite metro routes:$`, tc.userHasFavoriteRoutes)
	scenario.Step(`^user "([^"]*)" views their route history$`, tc.viewRouteHistory)
	scenario.Step(`^user "([^"]*)" views details for historical route ID (\d+)$`, tc.viewHistoricalRoute)
	scenario.Step(`^user "([^"]*)" views their favorite metro routes$`, tc.viewFavoriteRoutes)
	scenario.Step(`^user "([^"]*)" views details for favorite route ID (\d+)$`, tc.viewFavoriteRoute)
	scenario.Step(`^the system succeeds with the following route history list:$`, tc.routeHistoryListIs)
	scenario.Step(`^the system succeeds with the following favorite routes list:$`, tc.favoriteRoutesListIs)
	scenario.Step(`^the system succeeds with the following detailed route breakdown:$`, tc.detailedRouteIs)
	scenario.Step(`^the journey requires (\d+) transfers?$`, tc.journeyRequiresTransfers)
	scenario.Step(`^the error "?(.*?)"? shall be raised$`, tc.errorShallBeRaised)
}

func (tc *viewRoutesTestContext) userHasRouteHistory(_ string, table *godog.Table) error {
	for _, row := range table.Rows[1:] {
		id, err := strconv.Atoi(row.Cells[0].Value)
		if err != nil {
			return fmt.Errorf("invalid route_id: %w", err)
		}
		for i := len(tc.routes.GetByUserID(tc.userID)) + 1; i <= id; i++ {
			origin, destination := row.Cells[1].Value, row.Cells[2].Value
			if i != id {
				origin, destination = fmt.Sprintf("Fixture origin %d", i), fmt.Sprintf("Fixture destination %d", i)
			}
			if err := tc.seedRoute(i, origin, destination); err != nil {
				return err
			}
		}
	}
	return nil
}

func (tc *viewRoutesTestContext) userHasFavoriteRoutes(_ string, table *godog.Table) error {
	for _, row := range table.Rows[1:] {
		id, err := strconv.Atoi(row.Cells[0].Value)
		if err != nil {
			return fmt.Errorf("invalid route_id: %w", err)
		}
		for i := len(tc.routes.GetByUserID(tc.userID)) + 1; i <= id; i++ {
			origin, destination := row.Cells[1].Value, row.Cells[2].Value
			if i != id {
				origin, destination = fmt.Sprintf("Fixture origin %d", i), fmt.Sprintf("Fixture destination %d", i)
			}
			if err := tc.seedRoute(i, origin, destination); err != nil {
				return err
			}
		}
		if err := tc.account.userStore.AddFavoriteRoute(tc.routes, tc.userID, row.Cells[1].Value, row.Cells[2].Value); err != nil {
			return fmt.Errorf("seeding favorite route %d: %w", id, err)
		}
	}
	return nil
}

func (tc *viewRoutesTestContext) seedRoute(number int, origin, destination string) error {
	route := viewRouteFixture(tc.userID, origin, destination)
	route.CreatedAt = time.Date(2025, 1, 1, 0, number, 0, 0, time.UTC)
	return tc.routes.Add(route)
}

func (tc *viewRoutesTestContext) viewRouteHistory(name string) error {
	if err := tc.requireCurrentUser(name); err != nil {
		return err
	}
	return tc.request(http.MethodGet, "/routes/history")
}

func (tc *viewRoutesTestContext) viewFavoriteRoutes(name string) error {
	if err := tc.requireCurrentUser(name); err != nil {
		return err
	}
	return tc.request(http.MethodGet, "/routes/favorites")
}

func (tc *viewRoutesTestContext) viewHistoricalRoute(name string, id int) error {
	if err := tc.requireCurrentUser(name); err != nil {
		return err
	}
	tc.routeNumber = id
	return tc.request(http.MethodGet, fmt.Sprintf("/api/routes/%d", id))
}

func (tc *viewRoutesTestContext) viewFavoriteRoute(name string, id int) error {
	return tc.viewHistoricalRoute(name, id)
}

func (tc *viewRoutesTestContext) request(method, path string) error {
	req, err := http.NewRequest(method, tc.account.server.URL+path, nil)
	if err != nil {
		return err
	}
	if tc.account.token != "" {
		req.Header.Set("Authorization", "Bearer "+tc.account.token)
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
	tc.account.statusCode = resp.StatusCode
	tc.account.contentType = resp.Header.Get("Content-Type")
	tc.account.response = string(body)
	return nil
}

func (tc *viewRoutesTestContext) routeHistoryListIs(table *godog.Table) error {
	return tc.routeListIs(table, false)
}

func (tc *viewRoutesTestContext) favoriteRoutesListIs(table *godog.Table) error {
	return tc.routeListIs(table, true)
}

func (tc *viewRoutesTestContext) routeListIs(table *godog.Table, favorites bool) error {
	if tc.account.statusCode != http.StatusOK {
		return fmt.Errorf("expected HTTP 200, got %d: %s", tc.account.statusCode, tc.account.response)
	}
	var response handlers.RoutesResponse
	if err := json.Unmarshal([]byte(tc.account.response), &response); err != nil {
		return err
	}
	if len(response.Routes) != len(table.Rows)-1 {
		return fmt.Errorf("expected %d routes, got %d", len(table.Rows)-1, len(response.Routes))
	}
	for i, row := range table.Rows[1:] {
		id, err := strconv.Atoi(row.Cells[0].Value)
		if err != nil {
			return fmt.Errorf("invalid route_id: %w", err)
		}
		route := response.Routes[i]
		if id != i+1 || route.Origin != row.Cells[1].Value || route.Destination != row.Cells[2].Value {
			return fmt.Errorf("route %d does not match expected %s -> %s", id, row.Cells[1].Value, row.Cells[2].Value)
		}
		if favorites {
			history := tc.routes.GetByUserID(tc.userID)
			if id > len(history) || history[id-1].ID != route.ID {
				return fmt.Errorf("favorite route %d does not match route history", id)
			}
		}
	}
	return nil
}

func (tc *viewRoutesTestContext) detailedRouteIs(table *godog.Table) error {
	if tc.account.statusCode != http.StatusOK {
		return fmt.Errorf("expected HTTP 200, got %d: %s", tc.account.statusCode, tc.account.response)
	}
	var response handlers.ViewRouteResponse
	if err := json.Unmarshal([]byte(tc.account.response), &response); err != nil {
		return err
	}
	if response.RouteNumber != tc.routeNumber || len(response.Steps) != len(table.Rows)-1 {
		return fmt.Errorf("route details do not match requested route %d", tc.routeNumber)
	}
	for i, row := range table.Rows[1:] {
		step := response.Steps[i]
		if row.Cells[0].Value != strconv.Itoa(i+1) ||
			step.Station != row.Cells[1].Value ||
			!strings.EqualFold(step.Line, row.Cells[2].Value) ||
			step.Direction != row.Cells[3].Value {
			return fmt.Errorf("route step %d does not match expected station, line, and direction", i+1)
		}
	}
	tc.viewedRoute = &response.Route
	return nil
}

func (tc *viewRoutesTestContext) journeyRequiresTransfers(expected int) error {
	if tc.viewedRoute == nil || tc.viewedRoute.Transfers != expected {
		return fmt.Errorf("expected %d transfers", expected)
	}
	return nil
}

func (tc *viewRoutesTestContext) errorShallBeRaised(message string) error {
	expectedStatus := http.StatusBadRequest
	if message == "Unauthorized request for unauthenticated user." {
		expectedStatus = http.StatusUnauthorized
	} else if message == "Route not found." {
		expectedStatus = http.StatusNotFound
	}
	if tc.account.statusCode != expectedStatus {
		return fmt.Errorf("expected HTTP %d, got %d: %s", expectedStatus, tc.account.statusCode, tc.account.response)
	}
	return tc.account.errorShallBeRaised(message)
}

func (tc *viewRoutesTestContext) requireCurrentUser(name string) error {
	if tc.account.token != "" && tc.account.currentUser.Username != name {
		return fmt.Errorf("user %q is not logged in", name)
	}
	return nil
}

func viewRouteFixture(userID uuid.UUID, origin, destination string) model.Route {
	route := *model.NewRoute(userID, origin, destination)
	if origin == "Sherbrooke" && destination == "Jean-Drapeau" {
		route.Steps = []model.RouteStep{
			{Station: "Sherbrooke", Line: "Orange", Direction: "Côte-Vertu"},
			{Station: "Berri-UQAM", Line: "Yellow", Direction: "Longueuil-Université de Sherbrooke"},
			{Station: "Jean-Drapeau", Line: "Yellow", Direction: "Longueuil-Université de Sherbrooke"},
		}
		route.Transfers = 1
	}
	return route
}
