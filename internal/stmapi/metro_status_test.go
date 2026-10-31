package stmapi

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

// Uses the i3 v2 shape in data/etatservice-response_1791074782849.json.
func TestParseMetroLineStatuses(t *testing.T) {
	alert := func(route, start, end, message, extraEntity string) string {
		return fmt.Sprintf(`{"active_periods":{"start":%s,"end":%s},
			"cause":null,"effect":null,
			"informed_entities":[{"route_short_name":%q}%s],
			"description_texts":[{"language":"en","text":%q}]}`,
			start, end, route, extraEntity, message)
	}
	alerts := []json.RawMessage{
		json.RawMessage(alert("1", "10", "null", "Normal métro service", "")),
		json.RawMessage(alert("2", "20", "null", "Service interruption", "")),
		json.RawMessage(alert("4", "10", "null", "Normal métro service", "")),
		json.RawMessage(alert("5", "10", "null", "Normal métro service", "")),
		json.RawMessage(alert("2", "5", "null", "Older line notice", "")),
		json.RawMessage(alert("1", "30", "null", "Station notice", `,{"stop_code":"10134"}`)),
		json.RawMessage(alert("10", "30", "null", "Bus interruption", "")),
		json.RawMessage(alert("1", "101", "null", "Future interruption", "")),
		json.RawMessage(alert("1", "40", "100", "Expired interruption", "")),
	}
	data, err := json.Marshal(map[string]any{"alerts": alerts})
	if err != nil {
		t.Fatal(err)
	}
	statuses, err := parseMetroLineStatuses(data, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(statuses) != 4 {
		t.Fatalf("got %d lines, want 4", len(statuses))
	}
	for i, line := range []string{"green", "yellow", "orange", "blue"} {
		want := "Normal"
		if line == "orange" {
			want = "Delay"
		}
		if statuses[i].Line != line || statuses[i].Status != want {
			t.Fatalf("unexpected status: %+v", statuses[i])
		}
	}
	if *statuses[2].Start != 20 || statuses[2].End != nil || statuses[2].Message != "Service interruption" {
		t.Fatalf("lost alert details: %+v", statuses[2])
	}
}

func TestParseMetroLineStatusesSavedResponse(t *testing.T) {
	data, err := os.ReadFile("../../data/etatservice-response_1791074782849.json")
	if err != nil {
		t.Fatal(err)
	}
	statuses, err := parseMetroLineStatuses(data, 1791074718)
	if err != nil {
		t.Fatal(err)
	}
	if len(statuses) != 4 {
		t.Fatalf("got %d lines, want 4", len(statuses))
	}
	for _, status := range statuses {
		if status.Status != "Normal" || status.Message != "Normal métro service" {
			t.Fatalf("station notice used as line status: %+v", status)
		}
	}
}

func TestParseMetroLineStatusesUnavailable(t *testing.T) {
	for _, data := range []string{`invalid`, `null`, `{}`, `{"alerts":[]}`,
		`{"alerts":[{"informed_entities":[{"route_short_name":"1"}]}]}`} {
		if _, err := parseMetroLineStatuses(json.RawMessage(data), 100); err == nil {
			t.Fatalf("expected unavailable for %s", data)
		}
	}
}
