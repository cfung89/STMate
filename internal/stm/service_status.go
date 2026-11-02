package stm

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/cfung89/stmate/internal/utils"
)

const serviceStatusURL = "https://api.stm.info/pub/od/i3/v2/messages/etatservice"

// GetServiceStatus fetches STM's service-status feed, including metro line alerts.
// Preserves the upstream JSON for callers to interpret.
func GetServiceStatus() (json.RawMessage, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	apiKey, err := utils.GetAPIKey()
	if err != nil {
		return nil, err
	}
	return getServiceStatus(client, serviceStatusURL, apiKey)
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
