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
	commandErr := RunAccessibility(client)
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	output, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	return string(output), commandErr
}
