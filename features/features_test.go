package features

import (
	"testing"

	"github.com/cfung89/stmate/features/sprinta"
	"github.com/cfung89/stmate/features/sprintb"
	"github.com/cucumber/godog"
)

func TestSprintA(t *testing.T) {
	// Run ID001
	id001Failed := !t.Run("ID001_Add_new_user", func(t *testing.T) {
		suite := godog.TestSuite{
			ScenarioInitializer: sprinta.InitializeAddUserScenario,
			Options: &godog.Options{
				Format:   "pretty",
				Paths:    []string{"sprinta/ID001_Add_new_user.feature"},
				TestingT: t,
			},
		}
		if suite.Run() != 0 {
			t.Fail()
		}
	})

	// Run ID002
	id002Failed := !t.Run("ID002_Query_Arrivals", func(t *testing.T) {
		suite := godog.TestSuite{
			ScenarioInitializer: sprinta.InitializeArrivalsScenario,
			Options: &godog.Options{
				Format:   "pretty",
				Paths:    []string{"sprinta/ID002_Query_next_train_arrival_time_per_metro_station.feature"},
				TestingT: t,
			},
		}
		if suite.Run() != 0 {
			t.Fail()
		}
	})

	// Run ID003
	id003Failed := !t.Run("ID003_Query_Accessibility", func(t *testing.T) {
		suite := godog.TestSuite{
			ScenarioInitializer: sprinta.InitializeAccessibilityScenario,
			Options: &godog.Options{
				Format:   "pretty",
				Paths:    []string{"sprinta/ID003_Query_accessibility_information_per_metro_station.feature"},
				TestingT: t,
			},
		}
		if suite.Run() != 0 {
			t.Fail()
		}
	})

	// Run ID004
	id004Failed := !t.Run("ID004_Query_Metro_Status", func(t *testing.T) {
		suite := godog.TestSuite{
			ScenarioInitializer: sprinta.InitializeMetroStatusScenario,
			Options: &godog.Options{
				Format:   "pretty",
				Paths:    []string{"sprinta/ID004_Query_status_of_metro_lines.feature"},
				TestingT: t,
			},
		}
		if suite.Run() != 0 {
			t.Fail()
		}
	})

	// Run ID005
	id005Failed := !t.Run("ID005_User_Login", func(t *testing.T) {
		suite := godog.TestSuite{
			ScenarioInitializer: sprinta.InitializeLoginScenario,
			Options: &godog.Options{
				Format:   "pretty",
				Paths:    []string{"sprinta/ID005_User_login.feature"},
				TestingT: t,
			},
		}
		if suite.Run() != 0 {
			t.Fail()
		}
	})

	// Final check at the end
	if id001Failed || id002Failed || id003Failed || id004Failed || id005Failed {
		t.Fatal("One or more Godog test suites failed")
	}
}

func TestSprintB(t *testing.T) {
	// Run ID006
	id006Failed := !t.Run("ID006_Edit_user_information", func(t *testing.T) {
		suite := godog.TestSuite{
			ScenarioInitializer: sprintb.InitializeEditUserInformationScenario,
			Options: &godog.Options{
				Format:   "pretty",
				Paths:    []string{"sprintb/ID006_Edit_user_information.feature"},
				TestingT: t,
			},
		}
		if suite.Run() != 0 {
			t.Fail()
		}
	})

	// Run ID007
	id007Failed := !t.Run("ID007_Delete_user_account", func(t *testing.T) {
		suite := godog.TestSuite{
			ScenarioInitializer: sprintb.InitializeDeleteUserAccountScenario,
			Options: &godog.Options{
				Format:   "pretty",
				Paths:    []string{"sprintb/ID007_Delete_user_account.feature"},
				TestingT: t,
			},
		}
		if suite.Run() != 0 {
			t.Fail()
		}
	})

	// Run ID023
	id023Failed := !t.Run("ID023_Add_favorite_metro_route", func(t *testing.T) {
		suite := godog.TestSuite{
			ScenarioInitializer: sprintb.InitializeAddFavoriteMetroRouteScenario,
			Options: &godog.Options{
				Format:   "pretty",
				Paths:    []string{"sprintb/ID023_Add_favorite_metro_route.feature"},
				TestingT: t,
			},
		}
		if suite.Run() != 0 {
			t.Fail()
		}
	})

	// Run ID024
	id024Failed := !t.Run("ID024_Remove_favorite_metro_route", func(t *testing.T) {
		suite := godog.TestSuite{
			ScenarioInitializer: sprintb.InitializeRemoveFavoriteMetroRouteScenario,
			Options: &godog.Options{
				Format:   "pretty",
				Paths:    []string{"sprintb/ID024_Remove_favorite_metro_route.feature"},
				TestingT: t,
			},
		}
		if suite.Run() != 0 {
			t.Fail()
		}
	})

	// Run ID025
	id025Failed := !t.Run("ID025_View_past_and_favorite_metro_routes", func(t *testing.T) {
		suite := godog.TestSuite{
			ScenarioInitializer: sprintb.InitializeViewPastAndFavoriteRoutesScenario,
			Options: &godog.Options{
				Format:   "pretty",
				Paths:    []string{"sprintb/ID025_View_past_and_favorite_metro_routes.feature"},
				TestingT: t,
			},
		}
		if suite.Run() != 0 {
			t.Fail()
		}
	})

	// Run ID029
	id029Failed := !t.Run("ID029_Plan_transit_route", func(t *testing.T) {
		suite := godog.TestSuite{
			ScenarioInitializer: sprintb.InitializePlanTransitRouteScenario,
			Options: &godog.Options{
				Format:   "pretty",
				Paths:    []string{"sprintb/ID029_Plan_transit_route.feature"},
				TestingT: t,
			},
		}
		if suite.Run() != 0 {
			t.Fail()
		}
	})

	// Run ID034
	id034Failed := !t.Run("ID034_Report_metro_incident", func(t *testing.T) {
		suite := godog.TestSuite{
			ScenarioInitializer: sprintb.InitializeReportMetroIncidentScenario,
			Options: &godog.Options{
				Format:   "pretty",
				Paths:    []string{"sprintb/ID034_Report_metro_incident.feature"},
				TestingT: t,
			},
		}
		if suite.Run() != 0 {
			t.Fail()
		}
	})

	// Final check at the end
	if id006Failed || id007Failed || id023Failed || id024Failed || id025Failed || id029Failed || id034Failed {
		t.Fatal("One or more Godog test suites failed")
	}
}
