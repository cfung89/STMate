package stmapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetServiceStatus(t *testing.T) {
	const payload = `{"messages":[]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.Header.Get("apiKey") != "test-key" || r.Header.Get("Accept") != "application/json" {
			t.Error("incorrect STM request")
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(payload))
	}))
	defer srv.Close()

	data, err := getServiceStatus(srv.Client(), srv.URL, "test-key")
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != payload {
		t.Fatalf("got %s, want %s", data, payload)
	}
}

func TestGetServiceStatusErrors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		key    string
		status int
		body   string
	}{
		{"missing key", "", http.StatusOK, `{}`},
		{"unauthorized", "test-key", http.StatusUnauthorized, `unauthorized`},
		{"unavailable", "test-key", http.StatusServiceUnavailable, `unavailable`},
		{"invalid JSON", "test-key", http.StatusOK, `invalid`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tc.key == "" {
					t.Error("request sent without API key")
				}
				w.WriteHeader(tc.status)
				w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			if _, err := getServiceStatus(srv.Client(), srv.URL, tc.key); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}
