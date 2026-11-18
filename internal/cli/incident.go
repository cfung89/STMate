package cli

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/cfung89/stmate/internal/handlers"
)

// RunReportIncident submits a report using the current login session.
func RunReportIncident(client *Client) error {
	cmd := flag.NewFlagSet("report-incident", flag.ContinueOnError)
	station := cmd.String("station", "", "Station name.")
	incidentType := cmd.String("type", "", "Incident type (e.g., 'Infrastructure or equipment hazard').")
	message := cmd.String("message", "", "Optional details; required for 'Other (please specify)'.")
	if err := cmd.Parse(os.Args[2:]); err != nil {
		return fmt.Errorf("Failed to parse flags: %w", err)
	}
	if cmd.NArg() != 0 {
		return fmt.Errorf("Unexpected arguments: %s", strings.Join(cmd.Args(), " "))
	}
	if strings.TrimSpace(*station) == "" {
		return fmt.Errorf("missing required flag: --station")
	}
	if strings.TrimSpace(*incidentType) == "" {
		return fmt.Errorf("missing required flag: --type")
	}
	response, err := request[string](client, http.MethodPost, "api/incidents", handlers.CreateIncidentRequest{
		Station: *station, IncidentType: *incidentType, Message: *message,
	}, true)
	if err != nil {
		return err
	}
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("%s", strings.TrimSpace(response.Body))
	}
	fmt.Println(strings.TrimSpace(response.Body))
	return nil
}
