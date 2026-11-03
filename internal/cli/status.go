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

	// Updated path to exactly match your Server Mux endpoints
	path := "metro/status"
	if *statusLine != "" {
		path = fmt.Sprintf("metro/status/%s", url.PathEscape(strings.ToLower(strings.TrimSpace(*statusLine))))
	}

	// Passing 'any' allows the generic engine to unmarshal the JSON payload into native Go map/slice types
	response, err := request[any](
		client, http.MethodGet,
		path,
		nil, true,
	)
	if err != nil {
		return err
	}

	// Convert the parsed body back to raw JSON bytes so we can strictly map it to our models
	bodyBytes, err := json.Marshal(response.Body)
	if err != nil {
		return fmt.Errorf("failed to process response payload: %w", err)
	}

	// Safely process errors returned by your WriteJSONError handler
	if response.StatusCode != http.StatusOK {
		var errBody struct {
			Message string `json:"message"`
		}
		if err := json.Unmarshal(bodyBytes, &errBody); err == nil && errBody.Message != "" {
			return fmt.Errorf("%s", errBody.Message)
		}
		return fmt.Errorf("unexpected error: status code %d", response.StatusCode)
	}

	var statuses []stm.MetroLineStatus

	// Check if the json payload structure represents an array or a single object literal
	if len(bodyBytes) > 0 && bodyBytes[0] == '[' {
		if err := json.Unmarshal(bodyBytes, &statuses); err != nil {
			return fmt.Errorf("Failed to parse status list: %w", err)
		}
	} else {
		var singleStatus stm.MetroLineStatus
		if err := json.Unmarshal(bodyBytes, &singleStatus); err != nil {
			return fmt.Errorf("Failed to parse line status: %w", err)
		}
		statuses = append(statuses, singleStatus)
	}

	printStatusTable(statuses)

	return nil
}

// Print formatted output for metro line statuses
func printStatusTable(statuses []stm.MetroLineStatus) {
	if len(statuses) == 0 {
		fmt.Println("No status information available")
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 4, ' ', 0)

	// Print header row
	fmt.Fprintln(w, "LINE\tSTATUS\tMESSAGE")

	// Print lines
	for _, status := range statuses {
		lineName := status.Line
		if len(lineName) > 0 {
			lineName = strings.ToUpper(lineName[:1]) + lineName[1:]
		}

		msg := strings.TrimSpace(status.Message)
		if msg == "" {
			msg = "-"
		}

		fmt.Fprintf(w, "%s\t%s\t%s\n", lineName, status.Status, msg)
	}

	w.Flush()
}
