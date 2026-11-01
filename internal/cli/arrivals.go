package cli

import (
	"flag"
	"fmt"
	"net/http"
	"os"

	"github.com/cfung89/stmate/internal/utils"
)

// Display arrival table
func RunShow(client *Client) error {
	displayCmd := flag.NewFlagSet("show", flag.ContinueOnError)
	displayStation := displayCmd.String("station", "", "Station name (e.g., 'Berri-UQAM').")
	displayLine := displayCmd.String("line", "", "Line colour (e.g., 'Green').")

	if err := displayCmd.Parse(os.Args[2:]); err != nil {
		return fmt.Errorf("Failed to parse flags: %w", err)
	}

	utils.CheckRequiredFlags(displayCmd, []string{"station", "direction"})

	response, err := request[arrivalsResponse](
		client, http.MethodGet,
		fmt.Sprintf("arrivals?station=%s&line=%s", *displayStation, *displayLine),
		nil, true,
	)
	if err != nil {
		return err
	}

	message := response.Body.Message
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("%s", message)
	}

	// formatted output for arrivals
	fmt.Printf("\nArrivals for %s (%s line)\nSource: %s\n\n", response.Body.Station, response.Body.Line, response.Body.Source)
	for _, direction := range response.Body.Directions {
		fmt.Printf("Towards %s:\n", direction.Destination)

		if len(direction.Arrivals) == 0 {
			if direction.Message != "" {
				fmt.Printf("  %s\n", direction.Message)
			} else {
				fmt.Println("  No arrivals available")
			}
			fmt.Println()
			continue
		}

		// print arrival times
		for _, arrival := range direction.Arrivals {
			fmt.Printf("  %s\n", arrival.Format("15:04"))
		}
		fmt.Println()
	}

	return nil
}
