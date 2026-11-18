package db

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/cfung89/stmate/internal/model"
)

// testIncident builds an incident with a fixed UTC timestamp. time.Now() carries
// a monotonic clock reading that is not saved to disk, so reflect.DeepEqual on
// a reloaded incident would fail even though the data is the same.
func testIncident(userID uuid.UUID, station string, incidentType model.IncidentType, message string) model.Incident {
	incident := *model.NewIncident(userID, station, incidentType, message)
	incident.CreatedAt = time.Date(2026, time.November, 17, 9, 30, 0, 0, time.UTC)
	return incident
}

func sameIncident(a, b model.Incident) bool {
	return a.ID == b.ID &&
		a.UserID == b.UserID &&
		a.Station == b.Station &&
		a.IncidentType == b.IncidentType &&
		a.Message == b.Message &&
		a.CreatedAt.Equal(b.CreatedAt)
}

func TestAddIncidentPersistence(t *testing.T) {
	for _, name := range []string{"success", "save failure"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "incidents.json")
			store, err := NewIncidentStore(path)
			if err != nil {
				t.Fatal(err)
			}

			userID := uuid.New()
			existing := testIncident(userID, "Station A", model.IncidentPassengerBehavior, "In the northbound train, middle car")
			if err := store.Add(existing); err != nil {
				t.Fatal(err)
			}

			added := testIncident(userID, "Station A", model.IncidentOther, "Water leaking from the ceiling")
			failSave := name == "save failure"
			if failSave {
				// The existing JSON file cannot be used as a directory.
				store.filePath = filepath.Join(path, "blocked.json")
			}
			if err := store.Add(added); (err != nil) != failSave {
				t.Fatalf("expected save failure=%t, got %v", failSave, err)
			}

			reloaded, err := NewIncidentStore(path)
			if err != nil {
				t.Fatal(err)
			}
			for _, saved := range []*IncidentStore{store, reloaded} {
				got, exists := saved.GetByID(added.ID)
				if exists == failSave || (exists && !sameIncident(got, added)) {
					t.Fatal("unexpected state for the added incident")
				}
				got, exists = saved.GetByID(existing.ID)
				if !exists || !sameIncident(got, existing) {
					t.Fatal("adding an incident changed another incident")
				}
			}
		})
	}
}

func TestAddIncidentDuplicateID(t *testing.T) {
	path := filepath.Join(t.TempDir(), "incidents.json")
	store, err := NewIncidentStore(path)
	if err != nil {
		t.Fatal(err)
	}

	original := testIncident(uuid.New(), "Station A", model.IncidentInfrastructureEquipment, "")
	if err := store.Add(original); err != nil {
		t.Fatal(err)
	}

	duplicate := original
	duplicate.Message = "Changed after the fact"
	if err := store.Add(duplicate); err == nil {
		t.Fatal("expected an error when adding an incident with an existing ID")
	}

	reloaded, err := NewIncidentStore(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, saved := range []*IncidentStore{store, reloaded} {
		got, exists := saved.GetByID(original.ID)
		if !exists || !sameIncident(got, original) {
			t.Fatal("duplicate Add overwrote the original incident")
		}
	}
}

// Every incident type must survive being saved and reloaded.
func TestIncidentTypesPersist(t *testing.T) {
	path := filepath.Join(t.TempDir(), "incidents.json")
	store, err := NewIncidentStore(path)
	if err != nil {
		t.Fatal(err)
	}

	userID := uuid.New()
	var incidents []model.Incident
	for incidentType := model.IncidentPassengerBehavior; incidentType <= model.IncidentOther; incidentType++ {
		incident := testIncident(userID, "Station A", incidentType, "details")
		incidents = append(incidents, incident)
		if err := store.Add(incident); err != nil {
			t.Fatal(err)
		}
	}

	reloaded, err := NewIncidentStore(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range incidents {
		got, exists := reloaded.GetByID(want.ID)
		if !exists || !sameIncident(got, want) {
			t.Fatalf("incident of type %q did not survive a reload", want.IncidentType)
		}
	}
}

func TestNewIncidentStoreStartsEmpty(t *testing.T) {
	store, err := NewIncidentStore(filepath.Join(t.TempDir(), "incidents.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, exists := store.GetByID(uuid.New()); exists {
		t.Fatal("new store should not contain any incident")
	}
}
