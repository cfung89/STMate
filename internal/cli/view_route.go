package cli

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/cfung89/stmate/internal/handlers"
	"github.com/cfung89/stmate/internal/model"
)

func RunViewRoute(client *Client) error {
	// Command
	cmd := flag.NewFlagSet("view-route", flag.ContinueOnError)

	routeID := cmd.String("id", "", "ID of the route to view.")

	// flags checking
	if err := cmd.Parse(os.Args[2:]); err != nil {
		return fmt.Errorf("Failed to parse flags: %w", err)
	}

	if cmd.NArg() != 0 {
		return fmt.Errorf("Unexpected arguments: %s", strings.Join(cmd.Args(), " "))
	}

	id := strings.TrimSpace(*routeID)

	if id == "" {
		return fmt.Errorf("missing required flag: --id")
	}

	// convert id and check
	if number, err := strconv.Atoi(id); err != nil || number < 1 {
		return fmt.Errorf("route ID must be a positive integer")
	}

	// req and response
	response, err := request[handlers.ViewRouteResponse](
		client, http.MethodGet,
		"api/routes/"+id,
		nil,
		true,
	)
	if err != nil {
		return err
	}

	// check status
	if response.StatusCode != http.StatusOK {
		if response.Body.Message != "" {
			return fmt.Errorf("%s", response.Body.Message)
		}
		return fmt.Errorf("Unexpected error: status code %d", response.StatusCode)
	}

	// print to cli.
	printRoute(response.Body.RouteNumber, response.Body.Route)

	return nil
}

func printRoute(routeNumber int, route model.Route) {
	// TODO: considering adding transfer steps when routing algo is done
	fmt.Printf("Route %d: %s to %s\n", routeNumber, route.Origin, route.Destination)
}
