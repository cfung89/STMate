package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/cfung89/stmate/internal/cli"
)

func main() {
	var err error

	// Initialize Client
	client := cli.NewClient()

	// Enforce subcommand
	if len(os.Args) < 2 {
		err = fmt.Errorf("Expected a subcommand.")
	}

	// Parse subcommands
	switch os.Args[1] {
	case "register":
		err = cli.RunRegister(client)

	case "login":
		err = cli.RunLogin(client)

	case "logout":
		err = cli.RunLogout(client)

	case "update", "update-account":
		err = cli.RunUpdateAccount(client)

	case "delete", "delete-account":
		err = cli.RunDeleteAccount(client)

	case "arrivals":
		err = cli.RunArrivals(client)

	case "accessibility":
		err = cli.RunAccessibility(client)

	case "status":
		err = cli.RunStatus(client)

	case "add-favorite-route":
		err = cli.RunAddFavoriteRoute(client)

	case "remove-favorite-route":
		err = cli.RunRemoveFavoriteRoute(client)

	case "favorite-routes":
		err = cli.RunFavoriteRoutes(client)

	case "create-route":
		err = cli.RunCreateRoute(client)

	case "view-route":
		err = cli.RunViewRoute(client)

	case "report", "report-incident":
		err = cli.RunReportIncident(client)

	case "routes":
		err = cli.RunPastRoutes(client)

	default:
		err = fmt.Errorf("Invalid subcommand.")
	}

	if err != nil {
		fmt.Printf("[Error] %s\n", strings.TrimSpace(err.Error()))
		os.Exit(1)
	}
}
