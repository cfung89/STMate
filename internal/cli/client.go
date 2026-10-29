package cli

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

func Run() error {
	registerCmd := flag.NewFlagSet("register", flag.ContinueOnError)
	registerName := registerCmd.String("name", "", "name")
	registerEmail := registerCmd.String("email", "", "email")
	registerPassword := registerCmd.String("password", "", "password")

	loginCmd := flag.NewFlagSet("login", flag.ContinueOnError)
	loginEmail := loginCmd.String("email", "", "email")
	loginPassword := loginCmd.String("password", "", "password")

	logoutCmd := flag.NewFlagSet("logout", flag.ContinueOnError)

	tokenPath := "db/token.json"

	// Arrival display
	displayCmd := flag.NewFlagSet("show", flag.ContinueOnError)
	displayStation := displayCmd.String("station", "", "station")
	displayLine := displayCmd.String("line", "", "line")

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

	case "login":
		if err := loginCmd.Parse(os.Args[2:]); err != nil {
			return fmt.Errorf("Failed to parse login flags: %w", err)
		}
		providedFlags := make(map[string]bool)
		loginCmd.Visit(func(f *flag.Flag) {
			providedFlags[f.Name] = true
		})

		if !providedFlags["email"] {
			return fmt.Errorf("Missing required flag: -email")
		}
		if !providedFlags["password"] {
			return fmt.Errorf("Missing required flag: -password")
		}

		user := map[string]string{
			"email":    *loginEmail,
			"password": *loginPassword,
		}

		userBody, err := json.Marshal(user)
		if err != nil {
			return fmt.Errorf("Failed to encode user data as JSON: %w", err)
		}

		response, err := http.Post("http://localhost:8080/login", "application/json", bytes.NewBuffer(userBody))
		if err != nil {
			return fmt.Errorf("Failed to send login request to server: %w", err)
		}

		defer response.Body.Close()

		responseBody, err := io.ReadAll(response.Body)
		if err != nil {
			return fmt.Errorf("Failed to read response body from server: %w", err)
		}

		var resp struct {
			Message string `json:"message"`
			Token   string `json:"token"`
			Expiry  string `json:"expiry"`
		}

		if err := json.Unmarshal(responseBody, &resp); err != nil {
			return fmt.Errorf("Unable to unmarshal JSON: %w", err)
		}
		if response.StatusCode != http.StatusOK {
			return fmt.Errorf("%s", resp.Message)
		}

		// save token in file
		tokenData := map[string]string{
			"token":  resp.Token,
			"expiry": resp.Expiry,
		}

		if err := writeTokenFile(tokenPath, tokenData); err != nil {
			fmt.Errorf("Login failed, unable to save the session token: %w", err)
		} else {
			fmt.Println(resp.Message)
		}

	case "logout":
		if err := logoutCmd.Parse(os.Args[2:]); err != nil {
			return fmt.Errorf("Failed to parse logout flags: %w", err)
		}

		// read token file to send authentication to backend
		tokenBytes, err := os.ReadFile(tokenPath)
		if err != nil {
			return fmt.Errorf("Not logged in to a session.")
		}

		var tokenData struct {
			Token string `json:"token"`
		}
		if err := json.Unmarshal(tokenBytes, &tokenData); err != nil {
			return fmt.Errorf("Failed to parse token data: %w", err)
		}

		logoutBody, err := json.Marshal(tokenData)
		if err != nil {
			return fmt.Errorf("Failed to encode token data as JSON: %w", err)
		}

		// send request to backend server
		response, err := http.Post("http://localhost:8080/logout", "application/json", bytes.NewBuffer(logoutBody))
		if err != nil {
			return fmt.Errorf("Failed to send logout request to server: %w", err)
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
		if response.StatusCode != http.StatusOK {
			return fmt.Errorf("%s", resp.Message)
		}

		// delete token file on client side
		if err := os.Remove(tokenPath); err != nil {
			fmt.Errorf("Logged out in server but unable to delete token file: %w", err)
		} else {
			fmt.Println(resp.Message)
		}

	// Arrival table display
	case "show":
		if err := displayCmd.Parse(os.Args[2:]); err != nil {
			return fmt.Errorf("Failed to parse arrival table display flags: %w", err)
		}

		// Check for existence of all required flags
		providedFlags := make(map[string]bool)
		displayCmd.Visit(func(f *flag.Flag) {
			providedFlags[f.Name] = true
		})

		if !providedFlags["station"] {
			return fmt.Errorf("Missing required flag: -station")
		}

		if !providedFlags["line"] {
			return fmt.Errorf("Missing required flag: -direction")
		}

		// read token file to send authentication through GET /arrivals request
		tokenBytes, err := os.ReadFile(tokenPath)
		if err != nil {
			return fmt.Errorf("Not logged in to a session.")
		}

		// retrieve token data
		var tokenData struct {
			Token string `json:"token"`
		}
		if err := json.Unmarshal(tokenBytes, &tokenData); err != nil {
			return fmt.Errorf("Failed to parse token data: %w", err)
		}

		// create the GET request at /arrivals, requiring authorization
		req, err := http.NewRequest(
			http.MethodGet,
			fmt.Sprintf("http://localhost:8080/arrivals?station=%s&line=%s", *displayStation, *displayLine),
			nil,
		)
		if err != nil {
			return fmt.Errorf("Failed to create a GET request to /arrivals with error %w", err)
		}
		// set authorization with the login session token data
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", tokenData.Token))

		response, err := http.DefaultClient.Do(req)
		if err != nil {
			return fmt.Errorf("Failed to send arrival display request for station %s to server: %w", *displayStation, err)
		}

		// TODO: Assuming correct response retrieved with the following structure. Not tested yet.
		// 		{
		//   "source": "development",
		//   "station": "Plamondon",
		//   "line": "Orange",
		//   "directions": [
		//     {
		//       "destination": "Montmorency",
		//       "arrivals": [
		//         "2026-10-28T12:04:00-04:00",
		//         "2026-10-28T12:09:00-04:00",
		//         "2026-10-28T12:14:00-04:00"
		//       ]
		//     },
		//     {
		//       "destination": "Côte-Vertu",
		//       "arrivals": [
		//         "2026-10-28T12:02:00-04:00",
		//         "2026-10-28T12:07:00-04:00"
		//       ]
		//     }
		//   ]
		// }

		defer response.Body.Close()

		// struct for json response
		var result struct {
			Source            string   `json:"source"`
			Station           string   `json:"station"`
			Line              string   `json:"line"`
			SelectionRequired bool     `json:"selection_required"`
			AvailableLines    []string `json:"available_lines"`
			Message           string   `json:"message"`
			Directions        []struct {
				Destination string      `json:"destination"`
				Arrivals    []time.Time `json:"arrivals"`
				Message     string      `json:"message"`
			} `json:"directions"`
		}

		// read arrivals response and unmarshal
		responseBody, err := io.ReadAll(response.Body)
		if err != nil {
			return fmt.Errorf("Failed to read arrivals response: %w", err)
		}

		if err := json.Unmarshal(responseBody, &result); err != nil {
			return fmt.Errorf("Failed to unmarshal arrivals response: %w", err)
		}

		if response.StatusCode != http.StatusOK {
			if result.Message != "" {
				return fmt.Errorf("Server error (%s): %s", response.Status, result.Message)
			}
			return fmt.Errorf("Server returned unexpected status: %s", response.Status)
		}

		// formatted output for arrivals
		fmt.Printf("\nArrivals for %s (%s line)\n", result.Station, result.Line)
		fmt.Printf("Source: %s\n\n", result.Source)

		for _, direction := range result.Directions {
			fmt.Printf("Towards %s:\n", direction.Destination)

			if len(direction.Arrivals) == 0 {
				if direction.Message != "" {
					fmt.Printf("  %s\n", direction.Message)
				} else {
					fmt.Println("  No arrivals available")
				}
				fmt.Println()
				continue
			}

			// print arrival times
			for _, arrival := range direction.Arrivals {
				fmt.Printf("  %s\n", arrival.Format("15:04"))
			}
			fmt.Println()
		}

	default:
		return fmt.Errorf("Invalid subcommand.")
	}

	return nil
}

func writeTokenFile(filePath string, tokenData map[string]string) error {
	bytes, err := json.MarshalIndent(tokenData, "", "  ")
	if err != nil {
		return err
	}

	tempFile := filePath + ".tmp"
	if err := os.WriteFile(tempFile, bytes, 0644); err != nil {
		return err
	}
	return os.Rename(tempFile, filePath)
}
