package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/model"
	"github.com/cfung89/stmate/internal/server"
)

// Goal: connect the development JSON to the authenticated handler.
// Inputs: temporary stores and one fixed-clock yellow-line request.
// Expected: shared interchange identity and the fixture's two yellow-line arrivals.
func TestDevelopmentArrivals(t *testing.T) {
	directory := t.TempDir()
	data, err := loadDevelopmentArrivals(filepath.Join("..", "..", "data", "arrivals_development.json"), directory)
	if err != nil {
		t.Fatal(err)
	}
	station, ok := data.Stations.GetByName("Station B")
	if !ok || len(data.Lines.GetByStationID(station.ID)) != 2 {
		t.Fatal("Station B should share one identity across both lines")
	}
	now, err := time.Parse(time.RFC3339, "2026-10-05T10:00:00-04:00")
	if err != nil {
		t.Fatal(err)
	}
	data.Now = func() time.Time { return now }

	sessions, err := db.NewSessionStore(filepath.Join(directory, "sessions.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := sessions.Add(model.Session{Token: "valid", ExpiresAt: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	handler := server.New(nil, sessions, data)
	req := httptest.NewRequest(http.MethodGet, "/arrivals?station=Station+B&line=yellow", nil)
	req.Header.Set("Authorization", "Bearer valid")
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("Expected 200, got %d: %s", res.Code, res.Body.String())
	}

	var body struct {
		Source     string
		Line       string
		Directions []struct {
			Destination string
			Arrivals    []string
		}
	}
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Source != "development" || body.Line != "yellow" || len(body.Directions) != 2 {
		t.Fatalf("Unexpected development response: %s", res.Body.String())
	}
	wantDestinations := [2]string{"Berri-UQAM", "Longueuil-Université-de-Sherbrooke"}
	wantTimes := [2][]string{{"2026-10-05T10:01:00-04:00"}, {"2026-10-05T10:03:00-04:00"}}
	for i, direction := range body.Directions {
		if direction.Destination != wantDestinations[i] || !reflect.DeepEqual(direction.Arrivals, wantTimes[i]) {
			t.Errorf("Unexpected direction: %+v", direction)
		}
	}
}

// Goal: avoid converting absent or malformed fixture data into empty schedules.
// Inputs: an unreadable file, malformed JSON, an empty day, and unavailable dates/services.
// Expected: explicit empty data succeeds; absent or malformed data returns an error.
func TestDevelopmentArrivalsErrors(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "fixture.json")
	if _, err := loadDevelopmentArrivals(path, directory); err == nil {
		t.Fatal("Expected an error for a missing fixture")
	}
	if err := os.WriteFile(path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadDevelopmentArrivals(path, directory); err == nil {
		t.Fatal("Expected an error for malformed JSON")
	}

	data, err := loadDevelopmentArrivals(filepath.Join("..", "..", "data", "arrivals_development.json"), directory)
	if err != nil {
		t.Fatal(err)
	}
	arrivals, err := data.Read("Station B", "yellow", time.Date(2026, 10, 6, 0, 0, 0, 0, time.UTC))
	if err != nil || arrivals == nil || len(arrivals) != 0 {
		t.Fatalf("Expected an available empty schedule, got %v, %v", arrivals, err)
	}
	if _, err := data.Read("Station C", "green", time.Date(2026, 10, 5, 0, 0, 0, 0, time.UTC)); err == nil {
		t.Fatal("Expected an error for an unavailable service")
	}
	if _, err := data.Read("Station A", "green", time.Date(2026, 10, 7, 0, 0, 0, 0, time.UTC)); err == nil {
		t.Fatal("Expected an error for an unknown service date")
	}
}
