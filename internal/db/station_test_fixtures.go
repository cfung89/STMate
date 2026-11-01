package db

import (
	"sort"
	"testing"
	"time"

	"github.com/cfung89/stmate/internal/model"
	"github.com/google/uuid"
)

type timetableFixture struct {
	model.Timetable
	ByDestination map[string][]time.Time
}

type stationTestFixtures struct {
	stationAGreen  model.Station
	stationBGreen  model.Station
	stationBYellow model.Station

	greenLine  model.Line
	yellowLine model.Line

	servicePeriods     map[string]*model.ServicePeriod
	timetables         map[string]timetableFixture
	scenarioTimetables map[string]timetableFixture
}

func newTimetableFixture(id uuid.UUID, byDestination map[string][]time.Time) timetableFixture {
	destinations := make([]string, 0, len(byDestination))
	for destination := range byDestination {
		destinations = append(destinations, destination)
	}
	sort.Strings(destinations)

	allTimes := make([]time.Time, 0)
	for _, destination := range destinations {
		allTimes = append(allTimes, byDestination[destination]...)
	}

	return timetableFixture{
		Timetable: model.Timetable{
			ID:       id,
			Schedule: allTimes,
		},
		ByDestination: byDestination,
	}
}

func createStationFixtures(t *testing.T) stationTestFixtures {
	t.Helper()

	location, err := time.LoadLocation("America/Toronto")
	if err != nil {
		t.Fatalf("Failed to load timezone: %v", err)
	}

	parseTime := func(value string) time.Time {
		t.Helper()

		result, err := time.ParseInLocation(
			"2006-01-02 15:04",
			value,
			location,
		)
		if err != nil {
			t.Fatalf("Failed to parse time %q: %v", value, err)
		}
		return result
	}

	greenLineID := uuid.New()
	yellowLineID := uuid.New()

	stationAGreenID := uuid.New()
	stationBGreenID := uuid.New()
	stationBYellowID := uuid.New()

	timetableAGreenID := uuid.New()
	timetableBGreenID := uuid.New()
	timetableBYellowID := uuid.New()

	servicePeriods := map[string]*model.ServicePeriod{
		"green_2026-10-05": {
			StartTime: parseTime("2026-10-05 05:00"),
			EndTime:   parseTime("2026-10-06 01:00"),
		},
		"yellow_2026-10-05": {
			StartTime: parseTime("2026-10-05 05:00"),
			EndTime:   parseTime("2026-10-06 01:00"),
		},
		"green_2026-10-06": {
			StartTime: parseTime("2026-10-06 05:00"),
			EndTime:   parseTime("2026-10-07 01:00"),
		},
		"yellow_2026-10-06": {
			StartTime: parseTime("2026-10-06 05:00"),
			EndTime:   parseTime("2026-10-07 01:00"),
		},
	}

	stationAGreen := model.Station{
		ID:            stationAGreenID,
		Name:          "Station A",
		LineID:        greenLineID,
		Operational:   true,
		TimetableID:   timetableAGreenID,
		ServicePeriod: servicePeriods["green_2026-10-05"],
		Accessibility: true,
		Fare:          3.75,
	}

	stationBGreen := model.Station{
		ID:            stationBGreenID,
		Name:          "Station B",
		LineID:        greenLineID,
		Operational:   true,
		TimetableID:   timetableBGreenID,
		ServicePeriod: servicePeriods["green_2026-10-05"],
		Accessibility: true,
		Fare:          3.75,
	}

	stationBYellow := model.Station{
		ID:            stationBYellowID,
		Name:          "Station B",
		LineID:        yellowLineID,
		Operational:   true,
		TimetableID:   timetableBYellowID,
		ServicePeriod: servicePeriods["yellow_2026-10-05"],
		Accessibility: true,
		Fare:          3.75,
	}

	greenLine := model.Line{
		ID:          greenLineID,
		Name:        "Green Line",
		Color:       "green",
		Stations:    []model.Station{stationAGreen, stationBGreen},
		Operational: true,
	}

	yellowLine := model.Line{
		ID:          yellowLineID,
		Name:        "Yellow Line",
		Color:       "yellow",
		Stations:    []model.Station{stationBYellow},
		Operational: true,
	}

	// Default timetables
	timetables := map[string]timetableFixture{
		"Station A": newTimetableFixture(timetableAGreenID, map[string][]time.Time{
			"Honoré-Beaugrand": {
				parseTime("2026-10-05 10:15"),
				parseTime("2026-10-05 09:58"),
				parseTime("2026-10-05 10:05"),
				parseTime("2026-10-05 10:00"),
				parseTime("2026-10-05 10:10"),
			},
			"Angrignon": {
				parseTime("2026-10-05 10:17"),
				parseTime("2026-10-05 10:07"),
				parseTime("2026-10-05 09:59"),
				parseTime("2026-10-05 10:12"),
				parseTime("2026-10-05 10:02"),
			},
		}),
		"Station B Green": newTimetableFixture(timetableBGreenID, map[string][]time.Time{
			"Honoré-Beaugrand": {
				parseTime("2026-10-05 10:00"),
			},
			"Angrignon": {
				parseTime("2026-10-05 10:02"),
			},
		}),
		"Station B Yellow": newTimetableFixture(timetableBYellowID, map[string][]time.Time{
			"Berri-UQAM": {
				parseTime("2026-10-05 10:01"),
			},
			"Longueuil-Université-de-Sherbrooke": {
				parseTime("2026-10-05 10:03"),
			},
		}),
	}

	// Scenario-specific timetables
	scenarioTimetables := map[string]timetableFixture{
		"fewer_than_three_arrivals": newTimetableFixture(timetableAGreenID, map[string][]time.Time{
			"Honoré-Beaugrand": {
				parseTime("2026-10-05 10:01"),
				parseTime("2026-10-06 05:05"),
			},
			"Angrignon": {
				parseTime("2026-10-05 10:09"),
				parseTime("2026-10-06 05:10"),
				parseTime("2026-10-05 10:04"),
			},
		}),
		"empty_honore_beaugrand": newTimetableFixture(timetableAGreenID, map[string][]time.Time{
			"Honoré-Beaugrand": {
				parseTime("2026-10-05 09:55"),
			},
			"Angrignon": {
				parseTime("2026-10-05 10:06"),
				parseTime("2026-10-05 10:01"),
			},
		}),
		"empty_angrignon": newTimetableFixture(timetableAGreenID, map[string][]time.Time{
			"Honoré-Beaugrand": {
				parseTime("2026-10-05 10:06"),
				parseTime("2026-10-05 10:01"),
			},
			"Angrignon": {
				parseTime("2026-10-05 09:55"),
			},
		}),
		"empty_schedules_during_open_service": newTimetableFixture(timetableAGreenID, map[string][]time.Time{
			"Honoré-Beaugrand": {
				parseTime("2026-10-05 09:50"),
			},
			"Angrignon": {
				parseTime("2026-10-05 09:55"),
			},
		}),
		"empty_schedules_during_closed_service": newTimetableFixture(timetableAGreenID, map[string][]time.Time{
			"Honoré-Beaugrand": {
				parseTime("2026-10-05 05:05"),
				parseTime("2026-10-06 05:05"),
			},
			"Angrignon": {
				parseTime("2026-10-05 05:10"),
				parseTime("2026-10-06 05:10"),
			},
		}),
		"midnight": newTimetableFixture(timetableAGreenID, map[string][]time.Time{
			"Honoré-Beaugrand": {
				parseTime("2026-10-06 00:14"),
				parseTime("2026-10-05 23:55"),
				parseTime("2026-10-06 00:04"),
				parseTime("2026-10-05 23:59"),
				parseTime("2026-10-06 00:09"),
			},
			"Angrignon": {
				parseTime("2026-10-06 00:16"),
				parseTime("2026-10-06 00:11"),
				parseTime("2026-10-06 00:01"),
				parseTime("2026-10-06 00:06"),
			},
		}),
		"unauthorized_station_A": newTimetableFixture(timetableAGreenID, map[string][]time.Time{
			"Honoré-Beaugrand": {
				parseTime("2026-10-05 10:05"),
			},
		}),
		"unauthorized_station_B_Yellow": newTimetableFixture(timetableBYellowID, map[string][]time.Time{
			"Berri-UQAM": {
				parseTime("2026-10-05 10:05"),
			},
		}),
	}

	return stationTestFixtures{
		stationAGreen:      stationAGreen,
		stationBGreen:      stationBGreen,
		stationBYellow:     stationBYellow,
		greenLine:          greenLine,
		yellowLine:         yellowLine,
		servicePeriods:     servicePeriods,
		timetables:         timetables,
		scenarioTimetables: scenarioTimetables,
	}
}
