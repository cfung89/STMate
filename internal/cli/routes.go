package cli

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"text/tabwriter"

	"github.com/cfung89/stmate/internal/handlers"
)

// RunPastRoutes displays the logged-in user's planned route history.
func RunPastRoutes(client *Client) error {
	routesCmd := flag.NewFlagSet("routes", flag.ContinueOnError)
	if err := routesCmd.Parse(os.Args[2:]); err != nil {
		return fmt.Errorf("Failed to parse flags: %w", err)
	}
	if routesCmd.NArg() != 0 {
		return fmt.Errorf("Unexpected arguments: %s", routesCmd.Arg(0))
	}

	response, err := request[handlers.PastRoutesResponse](client, http.MethodGet, "routes/history", nil, true)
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
		fmt.Println("No past routes found")
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "ROUTE ID\tORIGIN\tDESTINATION")
	for _, route := range response.Body.Routes {
		fmt.Fprintf(w, "%s\t%s\t%s\n", route.ID.String(), route.Origin, route.Destination)
	}
	w.Flush()
	return nil
}
