package cli

import (
	"flag"
	"fmt"
	"net/http"
	"os"

	"github.com/cfung89/stmate/internal/utils"
)

func RunRegister(client *Client) error {
	registerCmd := flag.NewFlagSet("register", flag.ContinueOnError)
	registerName := registerCmd.String("name", "", "Full name of your account.")
	registerEmail := registerCmd.String("email", "", "Email for user registration.")
	registerPassword := registerCmd.String("password", "", "A secure password for the new STMate account.")

	if err := registerCmd.Parse(os.Args[2:]); err != nil {
		return fmt.Errorf("Failed to parse flags: %w", err)
	}

	utils.CheckRequiredFlags(registerCmd, []string{"name", "email", "password"})

	data := map[string]string{
		"name":     *registerName,
		"email":    *registerEmail,
		"password": *registerPassword,
	}

	response, err := request[string](client, http.MethodPost, "register", data, false)
	if err != nil {
		return err
	}

	if response.StatusCode != http.StatusCreated {
		return fmt.Errorf("%s", response.Body)
	}
	fmt.Println(response.Body)

	return nil
}

func RunLogin(client *Client) error {
	loginCmd := flag.NewFlagSet("login", flag.ContinueOnError)
	loginEmail := loginCmd.String("email", "", "Email associated with your account.")
	loginPassword := loginCmd.String("password", "", "Password to log into your account.")

	if err := loginCmd.Parse(os.Args[2:]); err != nil {
		return fmt.Errorf("Failed to parse flags: %w", err)
	}

	utils.CheckRequiredFlags(loginCmd, []string{"email", "password"})

	data := map[string]string{
		"email":    *loginEmail,
		"password": *loginPassword,
	}

	response, err := request[loginResponse](client, http.MethodPost, "login", data, false)
	if err != nil {
		return err
	}

	message := response.Body.Message
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("%s", message)
	}

	// Save token in file
	tokenData := map[string]string{
		"token":  response.Body.Token,
		"expiry": response.Body.Expiry,
	}

	if err := writeToken(tokenPath, tokenData); err != nil {
		return fmt.Errorf("Login failed, unable to save the session token: %w", err)
	}
	fmt.Println(message)

	return nil
}

func RunLogout(client *Client) error {
	logoutCmd := flag.NewFlagSet("logout", flag.ContinueOnError)

	if err := logoutCmd.Parse(os.Args[2:]); err != nil {
		return fmt.Errorf("Failed to parse flags: %w", err)
	}

	// read token file to send authentication to backend
	token, err := readToken()
	if err != nil {
		return err
	}
	data := map[string]string{"token": token}

	response, err := request[string](client, http.MethodPost, "logout", data, false)
	if err != nil {
		return err
	}

	if response.StatusCode != http.StatusCreated {
		return fmt.Errorf("%s", response.Body)
	}

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("%s", response.Body)
	}

	// delete token file on client side
	if err := os.Remove(tokenPath); err != nil {
		return fmt.Errorf("Logged out in server but unable to delete token file: %w", err)
	}
	fmt.Println(response.Body)

	return nil
}
