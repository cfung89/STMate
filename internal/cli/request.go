package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/cfung89/stmate/internal/utils"
)

const clientTimeout = 15 * time.Second

// Wraps the logic for interacting with the backend API.
type Client struct {
	BaseURL string
	HTTP    *http.Client
}

// Response struct returned by generic request function
type Response[T any] struct {
	StatusCode  int
	ContentType string
	Body        T
}

// Initializes a new API client with a standard timeout.
func NewClient() *Client {
	return &Client{
		// May update base URL to be based on environment variables, if needed
		BaseURL: fmt.Sprintf("%s:%d", utils.BASE_URL, utils.PORT),
		HTTP: &http.Client{
			Timeout: clientTimeout,
		},
	}
}

// Handles generic logic for sending requests to the server.
func request[T any](c *Client, method, path string, payload any, authenticate bool) (*Response[T], error) {
	url := fmt.Sprintf("%s/%s", c.BaseURL, path)

	var data io.Reader = nil
	if payload != nil {
		jsonData, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("Failed to marshal request: %w", err)
		}
		data = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequest(method, url, data)
	if err != nil {
		return nil, fmt.Errorf("Failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if authenticate {
		token, err := readToken()
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	}

	response, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Request failed: %w", err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("Failed to read response body: %w", err)
	}

	contentType := response.Header.Get("Content-Type")
	var result T

	if strings.Contains(contentType, "application/json") {
		if err := json.Unmarshal(body, &result); err != nil {
			return nil, fmt.Errorf("Unable to unmarshal response: %w", err)
		}
	} else if strings.Contains(contentType, "text/plain") {
		// T must be a string (type assertion)
		var rawText any = string(body)
		if parsed, ok := rawText.(T); ok {
			result = parsed
		} else {
			return nil, fmt.Errorf("Expected response type to match string for 'text/plain'")
		}
	} else {
		return nil, fmt.Errorf("Unknown Content-Type header: %s", contentType)
	}

	return &Response[T]{
		StatusCode:  response.StatusCode,
		ContentType: contentType,
		Body:        result,
	}, nil
}
