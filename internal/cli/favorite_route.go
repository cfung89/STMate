package cli

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/cfung89/stmate/internal/handlers"
)

func RunAddFavoriteRoute(client *Client) error {
	cmd := flag.NewFlagSet("add-favorite-route", flag.ContinueOnError)
	origin := cmd.String("origin", "", "Origin station name.")
	destination := cmd.String("destination", "", "Destination station name.")
	if err := cmd.Parse(os.Args[2:]); err != nil {
		return fmt.Errorf("Failed to parse flags: %w", err)
	}
	if cmd.NArg() != 0 {
		return fmt.Errorf("Unexpected arguments: %s", strings.Join(cmd.Args(), " "))
	}
	if strings.TrimSpace(*origin) == "" {
		return fmt.Errorf("missing required flag: --origin")
	}
	if strings.TrimSpace(*destination) == "" {
		return fmt.Errorf("missing required flag: --destination")
	}
	response, err := request[string](client, http.MethodPost, "api/routes/favorites", handlers.AddFavoriteRouteRequest{
		Origin: *origin, Destination: *destination,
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

func RunRemoveFavoriteRoute(client *Client) error {
	cmd := flag.NewFlagSet("remove-favorite-route", flag.ContinueOnError)
	origin := cmd.String("origin", "", "Origin station name.")
	destination := cmd.String("destination", "", "Destination station name.")
	if err := cmd.Parse(os.Args[2:]); err != nil {
		return fmt.Errorf("Failed to parse flags: %w", err)
	}
	if cmd.NArg() != 0 {
		return fmt.Errorf("Unexpected arguments: %s", strings.Join(cmd.Args(), " "))
	}
	if strings.TrimSpace(*origin) == "" {
		return fmt.Errorf("missing required flag: --origin")
	}
	if strings.TrimSpace(*destination) == "" {
		return fmt.Errorf("missing required flag: --destination")
	}

	response, err := request[string](client, http.MethodDelete, "api/routes/favorites", handlers.RemoveFavoriteRouteRequest{
		Origin: *origin, Destination: *destination,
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
