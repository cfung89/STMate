package db

type AccessibilityFixture struct {
	StationName      string
	HasElevator      bool
	HasEscalatorUp   bool
	HasEscalatorDown bool
	DataUnavailable  bool
}

type AccessibilityTestFixtures struct {
    Stations map[string]AccessibilityFixture
}

func CreateAccessibilityFixtures() AccessibilityTestFixtures {
	stations := map[string]AccessibilityFixture{
		"Angrignon": {
			StationName: "Angrignon",
		},
		"Jolicoeur": {
			StationName: "Jolicoeur",
			HasElevator: true,
		},
		"Berri-UQAM": {
			StationName:      "Berri-UQAM",
			HasElevator:      true,
			HasEscalatorUp:   true,
			HasEscalatorDown: true,
		},
		"Viau": {
			StationName:    "Viau",
			HasElevator:    true,
			HasEscalatorUp: true,
		},
		"Peel": {
			StationName:      "Peel",
			HasEscalatorUp:   true,
			HasEscalatorDown: true,
		},
		"Saint-Laurent": {
			StationName:    "Saint-Laurent",
			HasEscalatorUp: true,
		},
		"Jean-Drapeau": {
			StationName: "Jean-Drapeau",
		},
		"Snowdon": {
			StationName:     "Snowdon",
			DataUnavailable: true,
		},
	}

	return AccessibilityTestFixtures{
		Stations: stations,
	}
}