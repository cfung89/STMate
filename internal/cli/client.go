package cli

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
)

func Run() error {
	registerCmd := flag.NewFlagSet("register", flag.ContinueOnError)
	registerName := registerCmd.String("name", "", "name")
	registerEmail := registerCmd.String("email", "", "email")
	registerPassword := registerCmd.String("password", "", "password")

	// enforce subcommand
	if len(os.Args) < 2 {
		return fmt.Errorf("Expected a subcommand.")
	}

	// parse subcommands
	switch os.Args[1] {
	case "register":
		if err := registerCmd.Parse(os.Args[2:]); err != nil {
			return fmt.Errorf("Failed to parse registration flags: %w", err)
		}

		providedFlags := make(map[string]bool)
		registerCmd.Visit(func(f *flag.Flag) {
			providedFlags[f.Name] = true
		})

		if !providedFlags["name"] {
			return fmt.Errorf("Missing required flag: -name")
		}
		if !providedFlags["email"] {
			return fmt.Errorf("Missing required flag: -email")
		}
		if !providedFlags["password"] {
			return fmt.Errorf("Missing required flag: -password")
		}

		user := map[string]string{
			"name":     *registerName,
			"email":    *registerEmail,
			"password": *registerPassword,
		}

		userBody, err := json.Marshal(user)
		if err != nil {
			return fmt.Errorf("Failed to encode user data as JSON: %w", err)
		}

		response, err := http.Post("http://localhost:8080/register", "application/json", bytes.NewBuffer(userBody))

		if err != nil {
			return fmt.Errorf("Failed to send registration request to server: %w", err)
		}

		defer response.Body.Close()

		responseBody, err := io.ReadAll(response.Body)
		if err != nil {
			return fmt.Errorf("Failed to read response body from server: %w", err)
		}

		var resp struct {
			Message string `json:"message"`
		}
		if err := json.Unmarshal(responseBody, &resp); err != nil {
			return fmt.Errorf("Unable to unmarshal JSON: %w", err)
		}
		if response.StatusCode != http.StatusCreated {
			return fmt.Errorf("%s", resp.Message)
		}

		fmt.Println(resp.Message)

	default:
		return fmt.Errorf("Invalid subcommand.")
	}

	return nil
}
