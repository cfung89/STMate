package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/model"
	"github.com/cfung89/stmate/internal/stmapi"
)

func arrivalTestTime(t *testing.T, value string) time.Time {
	t.Helper()
	at, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatal(err)
	}
	return at
}

func arrivalTestData(t *testing.T) *ArrivalData {
	t.Helper()
	periods := []ArrivalPeriod{
		{
			ServiceDate: arrivalTestTime(t, "2026-10-05T00:00:00-04:00"),
			ServicePeriod: model.ServicePeriod{
				StartTime: arrivalTestTime(t, "2026-10-05T05:00:00-04:00"),
				EndTime:   arrivalTestTime(t, "2026-10-06T01:00:00-04:00"),
			},
		},
		{
			ServiceDate: arrivalTestTime(t, "2026-10-06T00:00:00-04:00"),
			ServicePeriod: model.ServicePeriod{
				StartTime: arrivalTestTime(t, "2026-10-06T05:00:00-04:00"),
				EndTime:   arrivalTestTime(t, "2026-10-07T01:00:00-04:00"),
			},
		},
	}
	data := &ArrivalData{
		Source: "development",
		Coverage: model.ServicePeriod{
			StartTime: arrivalTestTime(t, "2026-10-05T00:00:00-04:00"),
			EndTime:   arrivalTestTime(t, "2026-10-07T01:00:00-04:00"),
		},
		Services: []ArrivalService{
			{Station: "Station A", Line: "green", Route: "green", Available: true,
				Destinations: [2]string{"Honoré-Beaugrand", "Angrignon"}, Periods: periods},
		},
	}
	data.Now = func() time.Time { return arrivalTestTime(t, "2026-10-05T10:00:00-04:00") }
	data.Read = func(station, line string, date time.Time) ([]stmapi.ScheduledArrival, error) {
		return []stmapi.ScheduledArrival{
			{Time: "10:02:00", Line: "green", Destination: "Angrignon"},
			{Time: "10:00:00", Line: "green", Destination: "Honoré-Beaugrand"},
			{Time: "10:03:00", Line: "yellow", Destination: "Longueuil-Université-de-Sherbrooke"},
			{Time: "10:01:00", Line: "yellow", Destination: "Berri-UQAM"},
		}, nil
	}
	return data
}

// Goal: return each direction's next arrivals within the current service period.
// Inputs: unsorted service-day times and fixed Toronto query instants.
// Expected: inclusive, ordered results, at most three per direction, without borrowing.
func TestNextArrivals(t *testing.T) {
	selection := stationSelection{
		Station: model.Station{Name: "Station A"},
		Line:    &model.Line{Name: "green"},
	}

	cases := []struct {
		name     string
		now      string
		arrivals [2][]string
		want     [2][]string
	}{
		{
			name: "normal arrivals", now: "2026-10-05T10:00:00-04:00",
			arrivals: [2][]string{
				{"10:15:00", "09:58:00", "10:05:00", "10:00:00", "10:10:00"},
				{"10:17:00", "10:07:00", "09:59:00", "10:12:00", "10:02:00"},
			},
			want: [2][]string{
				{"2026-10-05 10:00", "2026-10-05 10:05", "2026-10-05 10:10"},
				{"2026-10-05 10:02", "2026-10-05 10:07", "2026-10-05 10:12"},
			},
		},
		{
			name: "fewer than three", now: "2026-10-05T10:00:00-04:00",
			arrivals: [2][]string{{"10:01:00", "29:05:00"}, {"10:09:00", "29:10:00", "10:04:00"}},
			want:     [2][]string{{"2026-10-05 10:01"}, {"2026-10-05 10:04", "2026-10-05 10:09"}},
		},
		{
			name: "empty first direction", now: "2026-10-05T10:00:00-04:00",
			arrivals: [2][]string{{"09:55:00"}, {"10:06:00", "10:01:00"}},
			want:     [2][]string{nil, {"2026-10-05 10:01", "2026-10-05 10:06"}},
		},
		{
			name: "empty second direction", now: "2026-10-05T10:00:00-04:00",
			arrivals: [2][]string{{"10:06:00", "10:01:00"}, {"09:55:00"}},
			want:     [2][]string{{"2026-10-05 10:01", "2026-10-05 10:06"}, nil},
		},
		{
			name: "both empty during service", now: "2026-10-05T10:00:00-04:00",
			arrivals: [2][]string{{"09:50:00"}, {"09:55:00"}},
		},
		{
			name: "before opening", now: "2026-10-05T04:59:00-04:00",
			arrivals: [2][]string{{"05:05:00", "29:05:00"}, {"05:10:00", "29:10:00"}},
		},
		{
			name: "at closing", now: "2026-10-06T01:00:00-04:00",
			arrivals: [2][]string{{"05:05:00", "29:05:00"}, {"05:10:00", "29:10:00"}},
		},
		{
			name: "after closing", now: "2026-10-06T02:00:00-04:00",
			arrivals: [2][]string{{"05:05:00", "29:05:00"}, {"05:10:00", "29:10:00"}},
		},
		{
			name: "midnight", now: "2026-10-05T23:58:00-04:00",
			arrivals: [2][]string{
				{"24:14:00", "23:55:00", "24:04:00", "23:59:00", "24:09:00"},
				{"24:16:00", "24:11:00", "24:01:00", "24:06:00"},
			},
			want: [2][]string{
				{"2026-10-05 23:59", "2026-10-06 00:04", "2026-10-06 00:09"},
				{"2026-10-06 00:01", "2026-10-06 00:06", "2026-10-06 00:11"},
			},
		},
		{
			name: "previous service date after midnight", now: "2026-10-06T00:03:00-04:00",
			arrivals: [2][]string{{"24:04:00", "25:00:00"}, {"24:06:00"}},
			want:     [2][]string{{"2026-10-06 00:04"}, {"2026-10-06 00:06"}},
		},
		{
			name: "at opening", now: "2026-10-05T05:00:00-04:00",
			arrivals: [2][]string{{"05:00:00"}, {"05:01:00"}},
			want:     [2][]string{{"2026-10-05 05:00"}, {"2026-10-05 05:01"}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data := arrivalTestData(t)
			data.Read = func(station, line string, date time.Time) ([]stmapi.ScheduledArrival, error) {
				if station != "Station A" || line != "green" || date.Format("20060102") != "20261005" {
					t.Fatalf("Wrong source request: %s, %s, %s", station, line, date)
				}
				var arrivals []stmapi.ScheduledArrival
				for i, destination := range data.Services[0].Destinations {
					for _, value := range tc.arrivals[i] {
						arrivals = append(arrivals, stmapi.ScheduledArrival{
							Time: value, Line: "green", Destination: destination,
						})
					}
				}
				return arrivals, nil
			}

			result, err := nextArrivals(data, selection, arrivalTestTime(t, tc.now))
			if err != nil {
				t.Fatal(err)
			}
			if len(result.Directions) != 2 {
				t.Fatalf("Expected both directions, got %+v", result)
			}
			for i, direction := range result.Directions {
				if direction.Destination != data.Services[0].Destinations[i] || direction.Arrivals == nil {
					t.Fatalf("Missing destination or arrival array: %+v", direction)
				}
				var got []string
				for _, at := range direction.Arrivals {
					got = append(got, at.Format("2006-01-02 15:04"))
				}
				if !reflect.DeepEqual(got, tc.want[i]) {
					t.Errorf("%s: expected %v, got %v", direction.Destination, tc.want[i], got)
				}
				message := ""
				if len(tc.want[i]) == 0 {
					message = "No trains scheduled"
				}
				if direction.Message != message {
					t.Errorf("Expected direction message %q, got %q", message, direction.Message)
				}
			}
			message := ""
			if len(tc.want[0])+len(tc.want[1]) == 0 {
				message = "No trains scheduled"
			}
			if result.Message != message {
				t.Errorf("Expected result message %q, got %q", message, result.Message)
			}
		})
	}
}

// Goal: connect authentication, station selection, and the JSON arrivals response.
// Inputs: authenticated station/line requests, including an interchange and invalid selections.
// Expected: selected-line arrivals, explicit line choices, or the exact required error.
func TestArrivals(t *testing.T) {
	data := arrivalTestData(t)
	data.Stations, data.Lines = selectionStores(t)
	greenService := data.Services[0]
	greenService.Station = "Station B"
	yellowService := ArrivalService{
		Station: "Station B", Line: "yellow", Route: "yellow", Available: true,
		Destinations: [2]string{"Berri-UQAM", "Longueuil-Université-de-Sherbrooke"},
		Periods:      greenService.Periods,
	}
	data.Services = append(data.Services, greenService, yellowService)

	sessions, err := db.NewSessionStore(filepath.Join(t.TempDir(), "sessions.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := sessions.Add(model.Session{Token: "valid", ExpiresAt: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	handler := New(nil, sessions, data)
	green := []directionResponse{
		{Destination: "Honoré-Beaugrand", Arrivals: []time.Time{arrivalTestTime(t, "2026-10-05T10:00:00-04:00")}},
		{Destination: "Angrignon", Arrivals: []time.Time{arrivalTestTime(t, "2026-10-05T10:02:00-04:00")}},
	}
	yellow := []directionResponse{
		{Destination: "Berri-UQAM", Arrivals: []time.Time{arrivalTestTime(t, "2026-10-05T10:01:00-04:00")}},
		{Destination: "Longueuil-Université-de-Sherbrooke", Arrivals: []time.Time{arrivalTestTime(t, "2026-10-05T10:03:00-04:00")}},
	}

	cases := []struct {
		name, query string
		status      int
		want        arrivalResponse
	}{
		{"automatic green", "station=Station+A", 200,
			arrivalResponse{Source: "development", Station: "Station A", Line: "green", Directions: green}},
		{"explicit green", "station=Station+B&line=green", 200,
			arrivalResponse{Source: "development", Station: "Station B", Line: "green", Directions: green}},
		{"explicit yellow", "station=Station+B&line=yellow", 200,
			arrivalResponse{Source: "development", Station: "Station B", Line: "yellow", Directions: yellow}},
		{"interchange choices", "station=Station+B", 200,
			arrivalResponse{Source: "development", Station: "Station B", SelectionRequired: true, AvailableLines: []string{"green", "yellow"}}},
		{"unknown station", "station=Station+X", 400,
			arrivalResponse{Message: "Unknown station"}},
		{"missing station", "", 400,
			arrivalResponse{Message: "Unknown station"}},
		{"wrong line", "station=Station+A&line=yellow", 400,
			arrivalResponse{Message: "Line does not serve this station"}},
		{"unknown line", "station=Station+A&line=unknown", 400,
			arrivalResponse{Message: "Line does not serve this station"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/arrivals?"+tc.query, nil)
			req.Header.Set("Authorization", "Bearer valid")
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)
			if res.Code != tc.status || res.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("Unexpected response: %d %s", res.Code, res.Body.String())
			}
			var body arrivalResponse
			if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(body, tc.want) {
				t.Errorf("Expected %+v, got %+v", tc.want, body)
			}
		})
	}
}

// Goal: distinguish unavailable or malformed schedule data from a valid empty schedule.
// Inputs: missing dependencies, missing coverage, acquisition errors, and invalid times.
// Expected: HTTP 503 with no arrivals or empty-schedule message.
func TestArrivalsUnavailable(t *testing.T) {
	cases := []struct {
		name   string
		change func(*ArrivalData)
	}{
		{"missing source", func(data *ArrivalData) { data.Read = nil }},
		{"missing service", func(data *ArrivalData) { data.Services = nil }},
		{"unavailable service", func(data *ArrivalData) { data.Services[0].Available = false }},
		{"missing periods", func(data *ArrivalData) { data.Services[0].Periods = nil }},
		{"missing destination", func(data *ArrivalData) { data.Services[0].Destinations[1] = "" }},
		{"outside coverage", func(data *ArrivalData) { data.Coverage.EndTime = data.Now() }},
		{"source failure", func(data *ArrivalData) {
			data.Read = func(string, string, time.Time) ([]stmapi.ScheduledArrival, error) { return nil, os.ErrNotExist }
		}},
		{"invalid time", func(data *ArrivalData) {
			data.Read = func(string, string, time.Time) ([]stmapi.ScheduledArrival, error) {
				return []stmapi.ScheduledArrival{{Time: "10:60:00", Line: "green", Destination: "Angrignon"}}, nil
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data := arrivalTestData(t)
			data.Stations, data.Lines = selectionStores(t)
			tc.change(data)
			res := httptest.NewRecorder()
			arrivalsHandler(data).ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/arrivals?station=Station+A", nil))
			var body map[string]json.RawMessage
			if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if res.Code != http.StatusServiceUnavailable || string(body["message"]) != `"Schedule information unavailable"` || len(body) != 1 {
				t.Fatalf("Unexpected unavailable response: %d %s", res.Code, res.Body.String())
			}
		})
	}
}
