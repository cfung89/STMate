package features

import (
	"testing"

	"github.com/cucumber/godog"
)

func TestFeatures(t *testing.T) {

	// Run ID001
	suiteID001 := godog.TestSuite{
		ScenarioInitializer: InitializeAddUserScenario,
		Options: &godog.Options{
			Format: "pretty",
			Paths:  []string{"ID001_Add_new_user.feature"},
			TestingT: t,
		},
	}

	id001Failed := suiteID001.Run() != 0

	// Run ID002
	suiteID002 := godog.TestSuite{
		ScenarioInitializer: InitializeArrivalsScenario,
		Options: &godog.Options{
			Format: "pretty",
			Paths:  []string{"ID002_Query_next_train_arrival_time_per_metro_station.feature"},
			TestingT: t,
		},
	}

	id002Failed := suiteID002.Run() != 0

	// Run ID003
	suiteID003 := godog.TestSuite{
		ScenarioInitializer: InitializeAccessibilityScenario,
		Options: &godog.Options{
			Format: "pretty",
			Paths:  []string{"ID003_Query_accessibility_information_per_metro_station.feature"},
			TestingT: t,
		},
	}

	id003Failed := suiteID003.Run() != 0

	// Run ID004
	suiteID004 := godog.TestSuite{
		ScenarioInitializer: InitializeMetroStatusScenario,
		Options: &godog.Options{
			Format: "pretty",
			Paths:  []string{"ID004_Query_status_of_metro_lines.feature"},
			TestingT: t,
		},
	}

	id004Failed := suiteID004.Run() != 0

	// Run ID005
	suiteID005 := godog.TestSuite{
		ScenarioInitializer: InitializeLoginScenario,
		Options: &godog.Options{
			Format: "pretty",
			Paths:  []string{"ID005_User_login.feature"},
			TestingT: t,
		},
	}

	id005Failed := suiteID005.Run() != 0

	if id001Failed || id002Failed || id003Failed || id004Failed || id005Failed {
		t.Fatal("Godog scenarios failed")
	}
}
