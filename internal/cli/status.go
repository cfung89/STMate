package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/cfung89/stmate/internal/stm"
)

// Display metro line status table
func RunStatus(client *Client) error {
	statusCmd := flag.NewFlagSet("status", flag.ContinueOnError)
	statusLine := statusCmd.String("line", "", "Line colour (Green, Yellow, Orange, Blue).")

	if err := statusCmd.Parse(os.Args[2:]); err != nil {
		return fmt.Errorf("Failed to parse flags: %w", err)
	}

	path := "metro/status"
	if *statusLine != "" {
		path = fmt.Sprintf("metro/status/%s", url.PathEscape(strings.ToLower(strings.TrimSpace(*statusLine))))
	}

	response, err := request[any](
		client, http.MethodGet,
		path,
		nil, true,
	)
	if err != nil {
		return err
	}

	if response.StatusCode != http.StatusOK {
		if bodyMap, ok := response.Body.(map[string]any); ok {
			if errMsg, exists := bodyMap["message"].(string); exists {
				return fmt.Errorf("%s", errMsg)
			}
		}
		return fmt.Errorf("unexpected error: status code %d", response.StatusCode)
	}

	var statuses []stm.MetroLineStatus

	switch data := response.Body.(type) {
	case []any:
		for _, item := range data {
			if m, ok := item.(map[string]any); ok {
				statuses = append(statuses, mapToStatus(m))
			}
		}
	case map[string]any:
		statuses = append(statuses, mapToStatus(data))
	default:
		return fmt.Errorf("unexpected dynamic response topology mapping format from backend server")
	}

	printStatusTable(statuses)
	return nil
}

func mapToStatus(m map[string]any) stm.MetroLineStatus {
	var s stm.MetroLineStatus
	
	if val, ok := m["line"].(string); ok {
		s.Line = val
	}
	if val, ok := m["status"].(string); ok {
		s.Status = val
	}
	if val, ok := m["message"].(string); ok {
		s.Message = val
	}
	
	if val, exists := m["cause"]; exists && val != nil {
		if bytes, err := json.Marshal(val); err == nil {
			s.Cause = json.RawMessage(bytes)
		}
	}
	if val, exists := m["effect"]; exists && val != nil {
		if bytes, err := json.Marshal(val); err == nil {
			s.Effect = json.RawMessage(bytes)
		}
	}

	if val, exists := m["start"]; exists && val != nil {
		if num, ok := val.(float64); ok { 
			startVal := int64(num)
			s.Start = &startVal
		}
	}
	if val, exists := m["end"]; exists && val != nil {
		if num, ok := val.(float64); ok {
			endVal := int64(num)
			s.End = &endVal
		}
	}
	
	return s
}

// Print formatted output for all metrics with unformatted raw epoch timestamps
func printStatusTable(statuses []stm.MetroLineStatus) {
	if len(statuses) == 0 {
		fmt.Println("No status information available")
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 4, ' ', 0)

	fmt.Fprintln(w, "LINE\tSTATUS\tCAUSE\tEFFECT\tSTART\tEND\tMESSAGE")

	for _, status := range statuses {
		lineName := status.Line
		if len(lineName) > 0 {
			lineName = strings.ToUpper(lineName[:1]) + lineName[1:]
		}

		causeStr := strings.Trim(string(status.Cause), `"'`)
		if causeStr == "" || causeStr == "null" || causeStr == "{}" {
			causeStr = "-"
		}
		effectStr := strings.Trim(string(status.Effect), `"'`)
		if effectStr == "" || effectStr == "null" || effectStr == "{}" {
			effectStr = "-"
		}

		startStr := "-"
		if status.Start != nil {
			startStr = fmt.Sprintf("%d", *status.Start)
		}
		
		endStr := "-"
		if status.End != nil {
			endStr = fmt.Sprintf("%d", *status.End)
		}

		msg := strings.TrimSpace(status.Message)
		if msg == "" {
			msg = "-"
		}

		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", lineName, status.Status, causeStr, effectStr, startStr, endStr, msg)
	}

	w.Flush()
}
