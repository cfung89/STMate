package cli

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/cfung89/stmate/internal/utils"
)

func readToken() (string, error) {
	// read token file to send authentication through GET /arrivals request
	tokenBytes, err := os.ReadFile(tokenPath)
	if err != nil {
		return "", fmt.Errorf("Not logged in to a session.")
	}

	// retrieve token data
	var tokenData struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(tokenBytes, &tokenData); err != nil {
		return "", fmt.Errorf("Failed to parse token data: %w", err)
	}
	return tokenData.Token, nil
}

func writeToken(filePath string, tokenData map[string]string) error {
	bytes, err := json.MarshalIndent(tokenData, "", "  ")
	if err != nil {
		return err
	}
	return utils.WriteFile(filePath, bytes)
}
