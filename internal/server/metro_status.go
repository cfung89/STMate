package server

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/cfung89/stmate/internal/stmapi"
)

type MetroStatusReader func() ([]stmapi.MetroLineStatus, error)

func metroStatusHandler(read MetroStatusReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		line := strings.ToLower(strings.TrimSpace(r.PathValue("line")))
		if line != "" && line != "green" && line != "yellow" && line != "orange" && line != "blue" {
			writeJSONError(w, "Unknown metro line.", http.StatusBadRequest)
			return
		}
		if read == nil {
			writeJSONError(w, "Metro line status information unavailable.", http.StatusServiceUnavailable)
			return
		}
		statuses, err := read()
		if err != nil || len(statuses) == 0 {
			writeJSONError(w, "Metro line status information unavailable.", http.StatusServiceUnavailable)
			return
		}
		var result any = statuses
		if line != "" {
			found := false
			for _, status := range statuses {
				if status.Line == line {
					result = status
					found = true
					break
				}
			}
			if !found {
				writeJSONError(w, "Metro line status information unavailable.", http.StatusServiceUnavailable)
				return
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	}
}
