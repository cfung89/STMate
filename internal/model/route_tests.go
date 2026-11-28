package model

import (
	"testing"

	"github.com/google/uuid"
)

func TestNewRoute(t *testing.T) {
	userID := uuid.New()

	tests := []struct {
		name          string
		origin        string
		destination   string
		wantErr       bool
		wantTransfers int
		wantStepCount int
		wantFirstLine string
		wantFirstDir  string
		wantLastLine  string
	}{
		{
			name:          "Direct route on Orange line",
			origin:        "McGill",
			destination:   "Berri-UQAM",
			wantErr:       false,
			wantTransfers: 0,
			wantStepCount: 3, // McGill -> Place-des-Arts -> Saint-Laurent -> Berri-UQAM (4 stations, 3 stops)
			wantFirstLine: "Green",
			wantFirstDir:  "Honoré-Beaugrand",
			wantLastLine:  "Green",
		},
		{
			name:          "Reverse direction on Orange line",
			origin:        "Montmorency",
			destination:   "Jean-Talon",
			wantErr:       false,
			wantTransfers: 0,
			wantStepCount: 8, // 8 stations total
			wantFirstLine: "Orange",
			wantFirstDir:  "Côte-Vertu",
			wantLastLine:  "Orange",
		},
		{
			name:          "Single transfer (Blue to Orange at Jean-Talon)",
			origin:        "Université-de-Montréal",
			destination:   "Beaubien",
			wantErr:       false,
			wantTransfers: 1,
			wantStepCount: 8, // 7 stops on Blue to Jean-Talon + 1 stop on Orange to Beaubien
			wantFirstLine: "Blue",
			wantFirstDir:  "Saint-Michel",
			wantLastLine:  "Orange",
		},
		{
			name:          "Tie-breaker: Least stops wins over direct line (Lionel-Groulx to Berri-UQAM)",
			origin:        "Lionel-Groulx",
			destination:   "Berri-UQAM",
			wantErr:       false,
			wantTransfers: 0, // Both Green and Orange are 7 stops, so 0 transfers wins!
			wantStepCount: 8,
		},
		{
			name:          "Least stops over fewer transfers (Vendôme to Atwater)",
			origin:        "Vendôme",
			destination:   "Atwater",
			wantErr:       false,
			wantTransfers: 1, // 3 stops via Lionel-Groulx (1 transfer) beats 15 stops via Berri-UQAM
			wantStepCount: 4,
			wantFirstLine: "Orange",
			wantFirstDir:  "Montmorency",
			wantLastLine:  "Green",
		},
		{
			name:          "Yellow line trip (Berri-UQAM to Longueuil)",
			origin:        "Berri-UQAM",
			destination:   "Longueuil-Université-de-Sherbrooke",
			wantErr:       false,
			wantTransfers: 0,
			wantStepCount: 3,
			wantFirstLine: "Yellow",
			wantFirstDir:  "Longueuil-Université-de-Sherbrooke",
			wantLastLine:  "Yellow",
		},
		{
			name:          "Same origin and destination",
			origin:        "Snowdon",
			destination:   "Snowdon",
			wantErr:       false,
			wantTransfers: 0,
			wantStepCount: 0,
		},
		{
			name:        "Invalid origin station",
			origin:      "Fake-Station",
			destination: "Berri-UQAM",
			wantErr:     true,
		},
		{
			name:        "Invalid destination station",
			origin:      "Berri-UQAM",
			destination: "Nowhere",
			wantErr:     true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			route, err := NewRoute(userID, tc.origin, tc.destination)

			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected an error for %q -> %q, got nil", tc.origin, tc.destination)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if route.UserID != userID {
				t.Errorf("got UserID %v, want %v", route.UserID, userID)
			}
			if route.Transfers != tc.wantTransfers {
				t.Errorf("got %d transfers, want %d", route.Transfers, tc.wantTransfers)
			}
			if len(route.Steps) != tc.wantStepCount {
				t.Errorf("got %d steps (%+v), want %d", len(route.Steps), route.Steps, tc.wantStepCount)
			}

			if tc.wantStepCount > 0 {
				first := route.Steps[0]
				last := route.Steps[len(route.Steps)-1]

				if tc.wantFirstLine != "" && first.Line != tc.wantFirstLine {
					t.Errorf("got first line %q, want %q", first.Line, tc.wantFirstLine)
				}
				if tc.wantFirstDir != "" && first.Direction != tc.wantFirstDir {
					t.Errorf("got first direction %q, want %q", first.Direction, tc.wantFirstDir)
				}
				if tc.wantLastLine != "" && last.Line != tc.wantLastLine {
					t.Errorf("got last line %q, want %q", last.Line, tc.wantLastLine)
				}
				if last.Station != tc.destination {
					t.Errorf("got final station %q, want %q", last.Station, tc.destination)
				}
			}
		})
	}
}
