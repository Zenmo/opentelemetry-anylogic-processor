package anylogicprocessor

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// APIClient is a client for querying the AnyLogic REST API
type APIClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// NewAPIClient creates a new AnyLogic REST API client
func NewAPIClient(baseURL, apiKey string, timeout time.Duration) *APIClient {
	return &APIClient{
		baseURL: strings.TrimSuffix(baseURL, "/"),
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

// GetModelMetadata queries the AnyLogic API for model name and version counter
func (c *APIClient) GetModelMetadata(ctx context.Context, modelUUID, versionID string) (*APIModelResponse, error) {
	url := fmt.Sprintf("%s/models/%s/versions/%s", c.baseURL, modelUUID, versionID)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add authorization header
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var modelData APIModelResponse
	if err := json.NewDecoder(resp.Body).Decode(&modelData); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &modelData, nil
}
