package stmapi

import (
	"encoding/json"
	"errors"
	"strings"
	"time"
)

type MetroLineStatus struct {
	Line    string          `json:"line"`
	Status  string          `json:"status"`
	Cause   json.RawMessage `json:"cause"`
	Effect  json.RawMessage `json:"effect"`
	Start   *int64          `json:"start"`
	End     *int64          `json:"end"`
	Message string          `json:"message"`
}

func GetMetroLineStatuses() ([]MetroLineStatus, error) {
	data, err := GetServiceStatus()
	if err != nil {
		return nil, err
	}
	return parseMetroLineStatuses(data, time.Now().Unix())
}

func parseMetroLineStatuses(data json.RawMessage, now int64) ([]MetroLineStatus, error) {
	var feed struct {
		Alerts []struct {
			ActivePeriods struct {
				Start *int64 `json:"start"`
				End   *int64 `json:"end"`
			} `json:"active_periods"`
			Cause            json.RawMessage `json:"cause"`
			Effect           json.RawMessage `json:"effect"`
			InformedEntities []struct {
				Route string `json:"route_short_name"`
				Stop  string `json:"stop_code"`
			} `json:"informed_entities"`
			Descriptions []struct {
				Language string `json:"language"`
				Text     string `json:"text"`
			} `json:"description_texts"`
		} `json:"alerts"`
	}
	if err := json.Unmarshal(data, &feed); err != nil {
		return nil, err
	}

	routes := map[string]string{"1": "green", "2": "orange", "4": "yellow", "5": "blue"}
	statuses := make(map[string]MetroLineStatus)
	for _, alert := range feed.Alerts {
		period := alert.ActivePeriods
		if period.Start == nil || *period.Start > now || (period.End != nil && *period.End <= now) {
			continue
		}
		stationAlert := false
		for _, entity := range alert.InformedEntities {
			stationAlert = stationAlert || entity.Stop != ""
		}
		if stationAlert {
			continue
		}
		message := ""
		for _, description := range alert.Descriptions {
			if description.Language == "en" {
				message = description.Text
				break
			}
			if message == "" || description.Language == "fr" {
				message = description.Text
			}
		}
		if strings.TrimSpace(message) == "" {
			continue
		}
		status := "Delay"
		if strings.EqualFold(strings.TrimSpace(message), "Normal métro service") ||
			strings.EqualFold(strings.TrimSpace(message), "Service normal du métro") {
			status = "Normal"
		}
		for _, entity := range alert.InformedEntities {
			line, ok := routes[entity.Route]
			if !ok {
				continue
			}
			// STM also publishes older informational notices for the same line.
			if previous, ok := statuses[line]; ok && *previous.Start >= *period.Start {
				continue
			}
			statuses[line] = MetroLineStatus{
				Line: line, Status: status, Cause: alert.Cause, Effect: alert.Effect,
				Start: period.Start, End: period.End, Message: message,
			}
		}
	}

	result := make([]MetroLineStatus, 0, 4)
	for _, line := range []string{"green", "yellow", "orange", "blue"} {
		status, ok := statuses[line]
		if !ok {
			return nil, errors.New("Metro line status information unavailable.")
		}
		result = append(result, status)
	}
	return result, nil
}
