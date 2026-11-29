package cli

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/cfung89/stmate/internal/handlers"
)

func RunFavoriteRoutes(client *Client) error {
	cmd := flag.NewFlagSet("favorite-routes", flag.ContinueOnError)
	if err := cmd.Parse(os.Args[2:]); err != nil {
		return fmt.Errorf("Failed to parse flags: %w", err)
	}
	if cmd.NArg() != 0 {
		return fmt.Errorf("Unexpected arguments: %s", strings.Join(cmd.Args(), " "))
	}

	response, err := request[handlers.RoutesResponse](client, http.MethodGet, "routes/favorites", nil, true)
	if err != nil {
		return err
	}
	if response.StatusCode != http.StatusOK {
		if response.Body.Message != "" {
			return fmt.Errorf("%s", response.Body.Message)
		}
		return fmt.Errorf("Unexpected error: status code %d", response.StatusCode)
	}

	if len(response.Body.Routes) == 0 {
		fmt.Println("No favorite routes found")
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "ROUTE ID\tORIGIN\tDESTINATION")
	for _, route := range response.Body.Routes {
		fmt.Fprintf(w, "%s\t%s\t%s\n", route.ID.String(), route.Origin, route.Destination)
	}
	return w.Flush()
}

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
