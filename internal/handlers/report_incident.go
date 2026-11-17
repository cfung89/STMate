package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/model"
	"github.com/cfung89/stmate/internal/stm"
)

const maxIncidentMessageLen = 2000

// IncidentType is the human-readable name (e.g. "Other (please specify)"),
// matching model.IncidentType.String().
type CreateIncidentRequest struct {
	Station      string `json:"station"`
	IncidentType string `json:"incident_type"`
	Message      string `json:"message"`
}

// parseIncidentType maps an incident name to its type using the model's own
// String() method. Update the upper bound if you add types after IncidentOther.
func parseIncidentType(name string) (model.IncidentType, bool) {
	for t := model.IncidentPassengerBehavior; t <= model.IncidentOther; t++ {
		if strings.EqualFold(t.String(), name) {
			return t, true
		}
	}
	return 0, false
}

// findStation looks a station up by name (case-insensitive, same matching as
// ArrivalsHandler) and returns its canonical name from the schedule.
func findStation(schedule *stm.Schedule, name string) (string, bool) {
	for _, s := range schedule.Stations {
		if strings.EqualFold(s.Name, name) {
			return s.Name, true
		}
	}
	return "", false
}

func CreateIncidentHandler(users *db.UserStore, incidents *db.IncidentStore, schedule *stm.Schedule) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, ok := GetSessionFromContext(r.Context())
		if !ok {
			WriteJSONError(w, errUnauthorized.Error(), http.StatusUnauthorized)
			return
		}
		if _, exists := users.GetByID(session.UserID); !exists {
			WriteJSONError(w, errUnauthorized.Error(), http.StatusUnauthorized)
			return
		}

		var input CreateIncidentRequest
		r.Body = http.MaxBytesReader(w, r.Body, 8192)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&input); err != nil {
			WriteJSONError(w, "Invalid request payload.", http.StatusBadRequest)
			return
		}
		if err := decoder.Decode(&struct{}{}); err != io.EOF {
			WriteJSONError(w, "Invalid request payload.", http.StatusBadRequest)
			return
		}

		station := strings.TrimSpace(input.Station)
		message := strings.TrimSpace(input.Message)

		incidentType, ok := parseIncidentType(strings.TrimSpace(input.IncidentType))
		if !ok {
			WriteJSONError(w, "Invalid incident type.", http.StatusBadRequest)
			return
		}
		if schedule == nil {
			WriteJSONError(w, errScheduleUnavailable.Error(), http.StatusServiceUnavailable)
			return
		}
		canonicalStation, found := findStation(schedule, station)
		if !found {
			WriteJSONError(w, "Unknown station.", http.StatusBadRequest)
			return
		}
		// "Other (please specify)" needs a description; optional for other types.
		if incidentType == model.IncidentOther && message == "" {
			WriteJSONError(w, "A message is required for this incident type.", http.StatusBadRequest)
			return
		}
		if utf8.RuneCountInString(message) > maxIncidentMessageLen {
			WriteJSONError(w, "Message is too long.", http.StatusBadRequest)
			return
		}

		// UserID comes from the session, never from the request body.
		incident := model.NewIncident(session.UserID, canonicalStation, incidentType, message)
		if err := incidents.Add(*incident); err != nil {
			WriteJSONError(w, "Failed to report incident.", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "The incident was successfully reported.",
		})
	}
}
