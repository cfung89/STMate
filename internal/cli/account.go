package cli

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// update one or more fields in an account
func RunUpdateAccount(client *Client) error {
	updateCmd := flag.NewFlagSet("update", flag.ContinueOnError)
	updateName := updateCmd.String("name", "", "New name for your account.")
	updateEmail := updateCmd.String("email", "", "New email for your account.")
	updatePassword := updateCmd.String("password", "", "New password for your account.")

	if err := updateCmd.Parse(os.Args[2:]); err != nil {
		return fmt.Errorf("Failed to parse flags: %w", err)
	}

	data := map[string]string{}
	updateCmd.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "name":
			data["name"] = *updateName
		case "email":
			data["email"] = *updateEmail
		case "password":
			data["password"] = *updatePassword
		}
	})

	if len(data) == 0 {
		return fmt.Errorf("missing required flag: --name, --email, or --password")
	}

	response, err := request[string](client, http.MethodPatch, "account", data, true)
	if err != nil {
		return err
	}

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("%s", response.Body)
	}

	fmt.Println(response.Body)

	return nil
}

// RunDeleteAccount asks for confirmation before deleting the current account.
func RunDeleteAccount(client *Client) error {
	deleteCmd := flag.NewFlagSet("delete", flag.ContinueOnError)
	deleteChoice := deleteCmd.String("choice", "", "Confirmation choice: yes or cancel.")

	if err := deleteCmd.Parse(os.Args[2:]); err != nil {
		return fmt.Errorf("Failed to parse flags: %w", err)
	}

	choice := strings.TrimSpace(*deleteChoice)
	if choice == "" {
		var err error
		choice, err = promptDeleteConfirmation(os.Stdin, os.Stdout)
		if err != nil {
			return err
		}
	}

	response, err := request[string](client, http.MethodDelete, "account", map[string]string{"choice": choice}, true)
	if err != nil {
		return err
	}

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("%s", response.Body)
	}

	fmt.Println(response.Body)

	if strings.EqualFold(strings.TrimSpace(choice), "yes") {
		if err := os.Remove(tokenPath); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("Account deleted but unable to delete the local session token: %w", err)
		}
	}

	return nil
}

func promptDeleteConfirmation(input io.Reader, output io.Writer) (string, error) {
	fmt.Fprint(output, "Are you sure you want to delete your account? (yes/cancel): ")

	scanner := bufio.NewScanner(input)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", fmt.Errorf("Failed to read confirmation: %w", err)
		}
		return "", fmt.Errorf("Argument not recognized. Please try again.")
	}

	return strings.TrimSpace(scanner.Text()), nil
}
