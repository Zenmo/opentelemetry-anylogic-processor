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

// AnyLogicCloudClient is a client for querying the AnyLogic REST API
type AnyLogicCloudClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// NewAnyLogicCloudClient creates a new AnyLogic REST API client
func NewAnyLogicCloudClient(baseURL, apiKey string, timeout time.Duration) *AnyLogicCloudClient {
	return &AnyLogicCloudClient{
		baseURL: strings.TrimSuffix(baseURL, "/"),
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

// GetModelMetadata queries the AnyLogic API for model name and version counter
func (c *AnyLogicCloudClient) GetModelMetadata(ctx context.Context, modelUUID string) (*GetModelResponse, error) {
	url := fmt.Sprintf("%s/models/%s", c.baseURL, modelUUID)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add authorization header
	req.Header.Set("Authorization", c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var modelData GetModelResponse
	if err := json.NewDecoder(resp.Body).Decode(&modelData); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &modelData, nil
}
