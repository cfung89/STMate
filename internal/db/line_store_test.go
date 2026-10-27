package db

import (
	"path/filepath"
	"testing"

	"github.com/cfung89/stmate/internal/model"
	"github.com/google/uuid"
)

func TestGetLinesByStationID(t *testing.T) {
	store, err := NewLineStore(filepath.Join(t.TempDir(), "lines.json"))
	if err != nil {
		t.Fatal(err)
	}
	station := model.Station{ID: uuid.New(), Name: "Station B"}
	for _, line := range []model.Line{
		{ID: uuid.New(), Name: "yellow", Stations: []model.Station{station}},
		{ID: uuid.New(), Name: "green", Stations: []model.Station{station, station}},
		{ID: uuid.New(), Name: "orange", Stations: []model.Station{{ID: uuid.New()}}},
	} {
		if err := store.Add(line); err != nil {
			t.Fatal(err)
		}
	}
	got := store.GetByStationID(station.ID)
	if len(got) != 2 || got[0].Name != "green" || got[1].Name != "yellow" {
		t.Fatalf("Expected green and yellow once each, in order; got %v", got)
	}
	if got := store.GetByStationID(uuid.New()); len(got) != 0 {
		t.Error("Unknown station should have no lines")
	}
	got[0].Stations[0].Name = "Changed"
	again := store.GetByStationID(station.ID)
	if again[0].Stations[0].Name != station.Name {
		t.Error("Changing a returned station changed the stored line")
	}
}
