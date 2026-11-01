package main

import (
	"fmt"
	"os"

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

	case "show":
		err = cli.RunShow(client)

	default:
		err = fmt.Errorf("Invalid subcommand.")
	}

	if err != nil {
		fmt.Printf("[Error] — %s\n", err.Error())
		os.Exit(1)
	}
}
