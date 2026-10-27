package server

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/model"
	"github.com/google/uuid"
)

func selectionStores(t *testing.T) (*db.StationStore, *db.LineStore) {
	t.Helper()
	dir := t.TempDir()
	stations, err := db.NewStationStore(filepath.Join(dir, "stations.json"))
	if err != nil {
		t.Fatal(err)
	}
	lines, err := db.NewLineStore(filepath.Join(dir, "lines.json"))
	if err != nil {
		t.Fatal(err)
	}
	greenID, yellowID := uuid.New(), uuid.New()
	a := model.Station{ID: uuid.New(), Name: "Station A", LineID: greenID}
	b := model.Station{ID: uuid.New(), Name: "Station B", LineID: greenID}
	c := model.Station{ID: uuid.New(), Name: "Station C"}
	for _, station := range []model.Station{a, b, c} {
		if err := stations.Add(station); err != nil {
			t.Fatal(err)
		}
	}
	for _, line := range []model.Line{
		{ID: yellowID, Name: "yellow", Stations: []model.Station{b}},
		{ID: greenID, Name: "green", Stations: []model.Station{a, b}},
	} {
		if err := lines.Add(line); err != nil {
			t.Fatal(err)
		}
	}

	return stations, lines
}

func TestSelectStationLine(t *testing.T) {
	stations, lines := selectionStores(t)
	a, _ := stations.GetByName("Station A")
	b, _ := stations.GetByName("Station B")

	cases := []struct {
		name, station, line, selected string
		available                     []string
		wantError                     string
	}{
		{"automatic line", "Station A", "", "green", []string{"green"}, ""},
		{"explicit line", "Station A", "green", "green", []string{"green"}, ""},
		{"interchange choices", "Station B", "", "", []string{"green", "yellow"}, ""},
		{"interchange green", "Station B", "green", "green", []string{"green", "yellow"}, ""},
		{"interchange yellow", "Station B", "yellow", "yellow", []string{"green", "yellow"}, ""},
		{"case and spaces", " station b ", " YELLOW ", "yellow", []string{"green", "yellow"}, ""},
		{"blank line", "Station A", "  ", "green", []string{"green"}, ""},
		{"unknown station", "Station X", "green", "", nil, "Unknown station"},
		{"missing station", "", "green", "", nil, "Unknown station"},
		{"wrong line", "Station A", "yellow", "", nil, "Line does not serve this station"},
		{"unknown line", "Station A", "unknown", "", nil, "Line does not serve this station"},
		{"no service", "Station C", "", "", nil, "No lines serve this station"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := selectStationLine(stations, lines, tc.station, tc.line)
			if tc.wantError != "" {
				if err == nil || err.Error() != tc.wantError {
					t.Fatalf("Expected error %q, got %v", tc.wantError, err)
				}
				if got.Line != nil {
					t.Error("Invalid request selected a line")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			wantStation := a.ID
			if tc.station == "Station B" || tc.name == "case and spaces" {
				wantStation = b.ID
			}
			if got.Station.ID != wantStation {
				t.Error("Selected the wrong station")
			}
			selected := ""
			if got.Line != nil {
				selected = got.Line.Name
			}
			if selected != tc.selected {
				t.Errorf("Expected selected line %q, got %q", tc.selected, selected)
			}
			var available []string
			for _, line := range got.AvailableLines {
				available = append(available, line.Name)
			}
			if !reflect.DeepEqual(available, tc.available) {
				t.Errorf("Expected available lines %v, got %v", tc.available, available)
			}
		})
	}
}
