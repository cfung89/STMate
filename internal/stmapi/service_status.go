package stmapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const serviceStatusURL = "https://api.stm.info/pub/od/i3/v2/messages/etatservice"

// APIKey is the shared STMate development key for STM API requests.
const APIKey = "l7050d3f5a445548b7abd03ad70411ed8f"

// GetServiceStatus fetches STM's service-status feed, including metro line alerts.
// Preserves the upstream JSON for callers to interpret.
func GetServiceStatus() (json.RawMessage, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	return getServiceStatus(client, serviceStatusURL, APIKey)
}

func getServiceStatus(client *http.Client, url, apiKey string) (json.RawMessage, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("STM API key is required")
	}

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("apiKey", apiKey)
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("STM returned HTTP %d", resp.StatusCode)
	}

	var data json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("invalid STM service status: %w", err)
	}
	return data, nil
}
