package main

import (
	"fmt"
	"os"

	"github.com/cfung89/stmate/internal/cli"
)

func main() {
	if err := cli.Run(); err != nil {
		fmt.Printf("Error: %s\n", err.Error())
		os.Exit(1)
	}
}
