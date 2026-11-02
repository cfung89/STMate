package cli

import (
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"text/tabwriter"

	"github.com/cfung89/stmate/internal/handlers"
	"github.com/cfung89/stmate/internal/stm"
	"github.com/cfung89/stmate/internal/utils"
)

// Display arrival table
func RunArrivals(client *Client) error {
	displayCmd := flag.NewFlagSet("arrivals", flag.ContinueOnError)
	displayStation := displayCmd.String("station", "", "Station name (e.g., 'Berri-UQAM').")
	displayLine := displayCmd.String("line", "", "Line colour (e.g., 'Green').")

	if err := displayCmd.Parse(os.Args[2:]); err != nil {
		return fmt.Errorf("Failed to parse flags: %w", err)
	}

	utils.CheckRequiredFlags(displayCmd, []string{"station"})

	stationEncoded := url.QueryEscape(*displayStation)
	lineEncoded := url.QueryEscape(*displayLine)
	response, err := request[handlers.ArrivalsResponse](
		client, http.MethodGet,
		fmt.Sprintf("arrivals?station=%s&line=%s", stationEncoded, lineEncoded),
		nil, true,
	)
	if err != nil {
		return err
	}

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("%s", response.Body.Message)
	}

	printArrivalTable(response.Body.Arrivals)

	return nil
}

// Print formatted output for arrivals
func printArrivalTable(arrivals []stm.ScheduledArrival) {
	if len(arrivals) == 0 {
		fmt.Println("No trains scheduled")
		return
	}

	// Group arrival times by destination and preserve order of appearance
	destMap := make(map[string][]string)
	var destinations []string

	for _, arr := range arrivals {
		if _, exists := destMap[arr.Destination]; !exists {
			destinations = append(destinations, arr.Destination)
		}
		destMap[arr.Destination] = append(destMap[arr.Destination], arr.Time)
	}

	// Find the maximum number of rows any single destination has (capped at 3)
	maxRows := 0
	for _, times := range destMap {
		if len(times) > maxRows {
			maxRows = len(times)
		}
	}
	if maxRows > 3 {
		maxRows = 3
	}

	// Initialize tabwriter
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)

	// Print header row
	for i, dest := range destinations {
		if i > 0 {
			fmt.Fprint(w, "\t")
		}
		fmt.Fprint(w, dest)
	}
	fmt.Fprintln(w)

	// Print rows
	for r := 0; r < maxRows; r++ {
		for i, dest := range destinations {
			if i > 0 {
				fmt.Fprint(w, "\t")
			}

			times := destMap[dest]
			if r < len(times) {
				fmt.Fprint(w, times[r])
			} else {
				fmt.Fprint(w, "")
			}
		}
		fmt.Fprintln(w)
	}

	w.Flush()
}
