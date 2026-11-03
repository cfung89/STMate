package cli

import (
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"

	"github.com/cfung89/stmate/internal/stm"
	"github.com/cfung89/stmate/internal/utils"
)

func RunAccessibility(client *Client) error {
	accessibilityCmd := flag.NewFlagSet("accessibility", flag.ContinueOnError)
	accessibilityStation := accessibilityCmd.String("station", "", "Station name (e.g., 'Berri-UQAM').")

	if err := accessibilityCmd.Parse(os.Args[2:]); err != nil {
		return fmt.Errorf("Failed to parse flags: %w", err)
	}

	if err := utils.CheckRequiredFlags(accessibilityCmd, []string{"station"}); err != nil {
		return err
	}

	stationEncoded := url.QueryEscape(*accessibilityStation)
	response, err := request[accessibilityResponse](
		client, http.MethodGet,
		fmt.Sprintf("accessibility?station=%s", stationEncoded),
		nil, true,
	)
	if err != nil {
		return err
	}

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("%s", response.Body.Message)
	}

	printAccessibility(response.Body.StationAccessibility)
	return nil
}

func printAccessibility(accessibility stm.StationAccessibility) {
	direction := ""
	switch {
	case accessibility.HasEscalatorUp && accessibility.HasEscalatorDown:
		direction = "up and down"
	case accessibility.HasEscalatorUp:
		direction = "up"
	case accessibility.HasEscalatorDown:
		direction = "down"
	}

	switch {
	case accessibility.HasElevator && direction != "":
		fmt.Printf("This station has elevator access and escalator access going %s.\n", direction)
	case accessibility.HasElevator:
		fmt.Println("This station has elevator access only.")
	case direction != "":
		fmt.Printf("This station has escalator access going %s only.\n", direction)
	default:
		fmt.Println("This station has no elevator access and no escalator access.")
	}
}
