package cli

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/model"
	"github.com/cfung89/stmate/internal/server"
	"github.com/cfung89/stmate/internal/stm"
)

func TestID003RunAccessibility(t *testing.T) {
	sessions, err := db.NewSessionStore(filepath.Join(t.TempDir(), "sessions.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := sessions.Add(model.Session{Token: "test-token", ExpiresAt: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	accessibility := make(stm.AccessibilityMap)
	for station, fixture := range db.CreateAccessibilityFixtures().Stations {
		accessibility[station] = stm.StationAccessibility{
			StationName:      fixture.StationName,
			HasElevator:      fixture.HasElevator,
			HasEscalatorUp:   fixture.HasEscalatorUp,
			HasEscalatorDown: fixture.HasEscalatorDown,
			DataUnavailable:  fixture.DataUnavailable,
		}
	}
	accessibility["Station & métro"] = stm.StationAccessibility{StationName: "Station & métro", HasElevator: true}
	serverData := &server.ServerData{
		SessionStore:  sessions,
		Accessibility: accessibility,
	}
	srv := httptest.NewServer(serverData.NewServer())
	defer srv.Close()
	client := &Client{BaseURL: srv.URL, HTTP: srv.Client()}

	for _, tc := range []struct {
		name    string
		station string
		token   string
		want    string
		wantErr string
	}{
		{"elevator and escalators up and down", "Berri-UQAM", "test-token", "This station has elevator access and escalator access going up and down.", ""},
		{"elevator only", "Jolicoeur", "test-token", "This station has elevator access only.", ""},
		{"elevator and escalator up", "Viau", "test-token", "This station has elevator access and escalator access going up.", ""},
		{"escalators up and down only", "Peel", "test-token", "This station has escalator access going up and down only.", ""},
		{"escalator up only", "Saint-Laurent", "test-token", "This station has escalator access going up only.", ""},
		{"no elevator or escalator", "Jean-Drapeau", "test-token", "This station has no elevator access and no escalator access.", ""},
		{"unavailable data", "Snowdon", "test-token", "", "An error has occurred; accessibility information is unavailable for this station."},
		{"unknown station", "Unknown-Station", "test-token", "", "Station not found."},
		{"invalid session", "Berri-UQAM", "invalid-token", "", "Unauthorized request for unauthenticated user."},
		{"no local session", "Berri-UQAM", "", "", "Unauthorized request for unauthenticated user."},
		{"encoded station name", "Station & métro", "test-token", "This station has elevator access only.", ""},
		{"empty station", "", "test-token", "", "missing required query parameter: station"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if tc.token != "" {
				if err := writeToken(tokenPath, map[string]string{"token": tc.token}); err != nil {
					t.Fatal(err)
				}
			}
			output, err := runAccessibilityCommand(t, client, "--station", tc.station)
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Fatalf("expected error %q, got %v", tc.wantErr, err)
				}
				if output != "" {
					t.Fatalf("unexpected success output: %q", output)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if output != tc.want+"\n" {
				t.Fatalf("expected output %q, got %q", tc.want+"\n", output)
			}
		})
	}
}

func TestID003RunAccessibilityMissingStationFlag(t *testing.T) {
	output, err := runAccessibilityCommand(t, nil)
	if err == nil || err.Error() != "missing required flag: --station" {
		t.Fatalf("expected missing station flag error, got %v", err)
	}
	if output != "" {
		t.Fatalf("unexpected success output: %q", output)
	}
}

func TestID003RunAccessibilityRequestErrors(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := writeToken(tokenPath, map[string]string{"token": "test-token"}); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, "invalid JSON")
	}))
	defer srv.Close()
	client := &Client{BaseURL: srv.URL, HTTP: srv.Client()}
	output, err := runAccessibilityCommand(t, client, "--station", "Berri-UQAM")
	if err == nil || output != "" {
		t.Fatalf("expected decoding error without success output, got %v, %q", err, output)
	}
	srv.Close()
	output, err = runAccessibilityCommand(t, client, "--station", "Berri-UQAM")
	if err == nil || !strings.Contains(err.Error(), "Request failed:") || output != "" {
		t.Fatalf("expected request error without success output, got %v, %q", err, output)
	}
}

func runAccessibilityCommand(t *testing.T, client *Client, args ...string) (string, error) {
	t.Helper()
	return runCLICommand(t, client, RunAccessibility, args...)
}

func runCLICommand(t *testing.T, client *Client, run func(*Client) error, args ...string) (string, error) {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	originalArgs, originalStdout := os.Args, os.Stdout
	os.Args = append([]string{"stmate", "accessibility"}, args...)
	os.Stdout = writer
	defer func() {
		os.Args, os.Stdout = originalArgs, originalStdout
		reader.Close()
		writer.Close()
	}()
	commandErr := run(client)
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	output, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	return string(output), commandErr
}

func TestRunReportIncident(t *testing.T) {
	for _, tc := range []struct {
		name, token, wantErr string
		args                 []string
	}{
		{"standard", "valid", "", []string{"--station", "Station A", "--type", "Infrastructure or equipment hazard"}},
		{"other with message", "valid", "", []string{"--station", "Station A", "--type", "Other (please specify)", "--message", "Water leaking"}},
		{"other missing message", "valid", "A message is required for this incident type.", []string{"--station", "Station A", "--type", "Other (please specify)"}},
		{"invalid type", "valid", "Invalid incident type.", []string{"--station", "Station A", "--type", "invalid"}},
		{"unknown station", "valid", "Unknown station.", []string{"--station", "Unknown", "--type", "Infrastructure or equipment hazard"}},
		{"invalid session", "invalid", "Unauthorized request for unauthenticated user.", []string{"--station", "Station A", "--type", "Infrastructure or equipment hazard"}},
		{"no session", "", "Unauthorized request for unauthenticated user.", []string{"--station", "Station A", "--type", "Infrastructure or equipment hazard"}},
		{"missing station", "valid", "missing required flag: --station", nil},
		{"missing type", "valid", "missing required flag: --type", []string{"--station", "Station A"}},
		{"unexpected argument", "valid", "Unexpected arguments: extra", []string{"extra"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			users, err := db.NewUserStore("users.json")
			if err != nil {
				t.Fatal(err)
			}
			user := model.NewUser("John", "john@example.com", "unused")
			if err := users.Add(*user); err != nil {
				t.Fatal(err)
			}
			sessions, err := db.NewSessionStore("sessions.json")
			if err != nil {
				t.Fatal(err)
			}
			if err := sessions.Add(model.Session{Token: "valid", UserID: user.ID, ExpiresAt: time.Now().Add(time.Hour)}); err != nil {
				t.Fatal(err)
			}
			incidents, err := db.NewIncidentStore("incidents.json")
			if err != nil {
				t.Fatal(err)
			}
			data := &server.ServerData{UserStore: users, SessionStore: sessions, IncidentStore: incidents, Schedule: &stm.Schedule{Stations: map[string]stm.Station{"a": {Name: "Station A"}}}}
			srv := httptest.NewServer(data.NewServer())
			defer srv.Close()
			if tc.token != "" {
				if err := writeToken(tokenPath, map[string]string{"token": tc.token}); err != nil {
					t.Fatal(err)
				}
			}
			output, err := runCLICommand(t, &Client{BaseURL: srv.URL, HTTP: srv.Client()}, RunReportIncident, tc.args...)
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr || output != "" {
					t.Fatalf("got output %q, error %v; want %q", output, err, tc.wantErr)
				}
				if _, err := os.Stat("incidents.json"); !os.IsNotExist(err) {
					t.Fatal("failed command persisted an incident")
				}
				return
			}
			if err != nil || output != "The incident was successfully reported.\n" {
				t.Fatalf("got output %q, error %v", output, err)
			}
			contents, err := os.ReadFile("incidents.json")
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(contents), user.ID.String()) || !strings.Contains(string(contents), "Station A") {
				t.Fatal("incident was not persisted for the logged-in user")
			}
			if tc.name == "other with message" && !strings.Contains(string(contents), "Water leaking") {
				t.Fatal("message was not persisted")
			}
		})
	}
}
