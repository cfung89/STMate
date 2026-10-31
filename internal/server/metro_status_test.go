package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cfung89/stmate/internal/stmapi"
)

func TestMetroStatusEndpoints(t *testing.T) {
	start := int64(14220)
	end := int64(23422)
	statuses := []stmapi.MetroLineStatus{
		{Line: "green", Status: "Normal"},
		{Line: "yellow", Status: "Delay", Cause: json.RawMessage(`"technical problem"`),
			Effect: json.RawMessage(`"no service"`), Start: &start, End: &end},
		{Line: "orange", Status: "Normal"},
		{Line: "blue", Status: "Normal"},
	}
	read := func() ([]stmapi.MetroLineStatus, error) { return statuses, nil }
	handler := NewWithMetroStatus(nil, nil, read)
	for _, path := range []string{"/metro/status", "/metro/status/green", "/metro/status/yellow", "/metro/status/BLUE"} {
		t.Run(path, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
			if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("unexpected response: %d %s", response.Code, response.Body.String())
			}
			var want any = statuses
			if path != "/metro/status" {
				index := map[string]int{"/metro/status/green": 0, "/metro/status/yellow": 1, "/metro/status/BLUE": 3}[path]
				want = statuses[index]
			}
			expected, _ := json.Marshal(want)
			if strings.TrimSpace(response.Body.String()) != string(expected) {
				t.Fatalf("got %s, want %s", response.Body.String(), expected)
			}
		})
	}
}

func TestMetroStatusEndpointErrors(t *testing.T) {
	for _, tc := range []struct {
		name    string
		path    string
		read    MetroStatusReader
		code    int
		message string
	}{
		{"unknown line", "/metro/status/pink", func() ([]stmapi.MetroLineStatus, error) {
			t.Fatal("STM called for unknown line")
			return nil, nil
		}, http.StatusBadRequest, "Unknown metro line."},
		{"missing source", "/metro/status", nil, http.StatusServiceUnavailable, "Metro line status information unavailable."},
		{"upstream failure", "/metro/status/green", func() ([]stmapi.MetroLineStatus, error) {
			return nil, errors.New("private upstream error")
		}, http.StatusServiceUnavailable, "Metro line status information unavailable."},
		{"empty feed", "/metro/status", func() ([]stmapi.MetroLineStatus, error) {
			return nil, nil
		}, http.StatusServiceUnavailable, "Metro line status information unavailable."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			NewWithMetroStatus(nil, nil, tc.read).ServeHTTP(response, httptest.NewRequest(http.MethodGet, tc.path, nil))
			var got map[string]string
			if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil || response.Code != tc.code || got["message"] != tc.message {
				t.Fatalf("unexpected response: %d %s", response.Code, response.Body.String())
			}
		})
	}
}
