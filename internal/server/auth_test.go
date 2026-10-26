package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/model"
)

func TestArrivalLogin(t *testing.T) {
	sessions, err := db.NewSessionStore(filepath.Join(t.TempDir(), "sessions.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, session := range []model.Session{
		{Token: "valid", ExpiresAt: time.Now().Add(time.Hour)},
		{Token: "expired", ExpiresAt: time.Now().Add(-time.Hour)},
		{Token: "revoked", ExpiresAt: time.Now().Add(time.Hour)},
	} {
		if err := sessions.Add(session); err != nil {
			t.Fatal(err)
		}
	}
	if err := sessions.RevokeSession("revoked"); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name   string
		header string
		status int
	}{
		{"missing token", "", http.StatusUnauthorized},
		{"unknown token", "Bearer unknown", http.StatusUnauthorized},
		{"expired token", "Bearer expired", http.StatusUnauthorized},
		{"logged out", "Bearer revoked", http.StatusUnauthorized},
		{"missing bearer token", "Bearer", http.StatusUnauthorized},
		{"wrong scheme", "Basic valid", http.StatusUnauthorized},
		{"extra fields", "Bearer valid extra", http.StatusUnauthorized},
		{"valid token", "Bearer valid", http.StatusNotImplemented},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/arrivals?station=Station+A&line=green", nil)
			req.Header.Set("Authorization", tc.header)
			res := httptest.NewRecorder()
			New(nil, sessions).ServeHTTP(res, req)
			if res.Code != tc.status {
				t.Fatalf("Expected status %d, got %d", tc.status, res.Code)
			}
			var body map[string]string
			if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			want := "Unauthorized request for unauthenticated user."
			if tc.status == http.StatusNotImplemented {
				want = "Arrival queries are not implemented yet."
			}
			if body["message"] != want {
				t.Errorf("Expected message %q, got %q", want, body["message"])
			}
		})
	}
}
