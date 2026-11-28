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
		wantValid     bool
		wantTransfers int
		wantStepCount int
		wantFirstLine string
		wantFirstDir  string
		wantLastLine  string
		wantDest      string
	}{
		{
			name:          "Direct route on Green line",
			origin:        "McGill",
			destination:   "Berri-UQAM",
			wantValid:     true,
			wantTransfers: 0,
			wantStepCount: 4, // McGill -> Place-des-Arts -> Saint-Laurent -> Berri-UQAM
			wantFirstLine: "Green",
			wantFirstDir:  "Honoré-Beaugrand",
			wantLastLine:  "Green",
			wantDest:      "Berri-UQAM",
		},
		{
			name:          "Reverse direction on Orange line",
			origin:        "Montmorency",
			destination:   "Jean-Talon",
			wantValid:     true,
			wantTransfers: 0,
			wantStepCount: 8,
			wantFirstLine: "Orange",
			wantFirstDir:  "Côte-Vertu",
			wantLastLine:  "Orange",
			wantDest:      "Jean-Talon",
		},
		{
			name:          "Single transfer (Blue to Orange at Jean-Talon)",
			origin:        "Université-de-Montréal",
			destination:   "Beaubien",
			wantValid:     true,
			wantTransfers: 1,
			wantStepCount: 8,
			wantFirstLine: "Blue",
			wantFirstDir:  "Saint-Michel",
			wantLastLine:  "Orange",
			wantDest:      "Beaubien",
		},
		{
			name:          "Tie-breaker: Least stops wins over direct line (Lionel-Groulx to Berri-UQAM)",
			origin:        "Lionel-Groulx",
			destination:   "Berri-UQAM",
			wantValid:     true,
			wantTransfers: 0,
			wantStepCount: 8,
			wantDest:      "Berri-UQAM",
		},
		{
			name:          "Least stops over fewer transfers (Vendôme to Atwater)",
			origin:        "Vendôme",
			destination:   "Atwater",
			wantValid:     true,
			wantTransfers: 1, // 3 stops via Lionel-Groulx (1 transfer) beats 15 stops via Berri-UQAM
			wantStepCount: 4,
			wantFirstLine: "Orange",
			wantFirstDir:  "Montmorency",
			wantLastLine:  "Green",
			wantDest:      "Atwater",
		},
		{
			name:          "Yellow line trip (Berri-UQAM to Longueuil)",
			origin:        "Berri-UQAM",
			destination:   "Longueuil-Université-de-Sherbrooke",
			wantValid:     true,
			wantTransfers: 0,
			wantStepCount: 3,
			wantFirstLine: "Yellow",
			wantFirstDir:  "Longueuil-Université-de-Sherbrooke",
			wantLastLine:  "Yellow",
			wantDest:      "Longueuil-Université-de-Sherbrooke",
		},
		{
			name:          "Case-insensitive and whitespace-trimmed station names",
			origin:        " sherbrooke ",
			destination:   "JEAN-DRAPEAU",
			wantValid:     true,
			wantTransfers: 1,
			wantStepCount: 3, // Sherbrooke -> Berri-UQAM -> Jean-Drapeau
			wantFirstLine: "Orange",
			wantFirstDir:  "Côte-Vertu",
			wantLastLine:  "Yellow",
			wantDest:      "Jean-Drapeau",
		},
		{
			name:          "Same origin and destination",
			origin:        "Snowdon",
			destination:   "Snowdon",
			wantValid:     false,
			wantTransfers: 0,
			wantStepCount: 0,
		},
		{
			name:          "Invalid origin station",
			origin:        "Fake-Station",
			destination:   "Berri-UQAM",
			wantValid:     false,
			wantTransfers: 0,
			wantStepCount: 0,
		},
		{
			name:          "Invalid destination station",
			origin:        "Berri-UQAM",
			destination:   "Nowhere",
			wantValid:     false,
			wantTransfers: 0,
			wantStepCount: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			route := NewRoute(userID, tc.origin, tc.destination)
			if route == nil {
				t.Fatalf("NewRoute(%q, %q) returned nil", tc.origin, tc.destination)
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

			if !tc.wantValid {
				if len(route.Steps) != 0 {
					t.Errorf("expected 0 steps for %q -> %q, got %+v", tc.origin, tc.destination, route.Steps)
				}
				return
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
				if last.Station != tc.wantDest {
					t.Errorf("got final station %q, want %q", last.Station, tc.wantDest)
				}
			}
		})
	}
}
