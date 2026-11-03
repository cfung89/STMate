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
		},
	}

	id001Failed := suiteID001.Run() != 0

	// Run ID003
	suiteID003 := godog.TestSuite{
		ScenarioInitializer: InitializeAccessibilityScenario,
		Options: &godog.Options{
			Format: "pretty",
			Paths:  []string{"ID003_Query_accessibility_information_per_metro_station.feature"},
		},
	}

	id003Failed := suiteID003.Run() != 0

	// Run ID005
	suiteID005 := godog.TestSuite{
		ScenarioInitializer: InitializeLoginScenario,
		Options: &godog.Options{
			Format: "pretty",
			Paths:  []string{"ID005_User_Login.feature"},
		},
	}

	id005Failed := suiteID005.Run() != 0

	if id001Failed || id003Failed || id005Failed {
		t.Fatal("Godog scenarios failed")
	}
}
