package cli

import (
	"flag"
	"fmt"
	"os"
)

func Run() error {
	// temporary placeholder/example
	registerCmd := flag.NewFlagSet("register", flag.ExitOnError) // subcommand
	registerName := registerCmd.String("name", "", "name")       // flag

	// enforce subcommand
	if len(os.Args) < 2 {
		return fmt.Errorf("Expected a subcommand.")
	}

	// parse subcommands
	switch os.Args[1] {
	case "register":
		registerCmd.Parse(os.Args[2:])
		fmt.Printf("Registered with name '%s'\n", *registerName)
	default:
		return fmt.Errorf("Invalid subcommand.")
	}

	return nil
}
