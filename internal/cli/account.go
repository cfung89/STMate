package cli

import (
	"flag"
	"fmt"
	"net/http"
	"os"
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
