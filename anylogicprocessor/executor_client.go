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

// AnyLogicExecutorClient is a client for querying the AnyLogic executor
type AnyLogicExecutorClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewAnyLogicExecutorClient creates a new executor client
func NewAnyLogicExecutorClient(baseURL string, timeout time.Duration) *AnyLogicExecutorClient {
	return &AnyLogicExecutorClient{
		baseURL: strings.TrimSuffix(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

// GetRunningTasks queries the executor /state endpoint for running tasks
func (c *AnyLogicExecutorClient) GetRunningTasks(ctx context.Context) (*ExecutorStateResponse, error) {
	url := c.baseURL + "/state"

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var state ExecutorStateResponse
	if err := json.NewDecoder(resp.Body).Decode(&state); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &state, nil
}

// FindTaskByIDPrefix finds a task by matching the first 8 hex digits of the task ID
func (c *AnyLogicExecutorClient) FindTaskByIDPrefix(tasks []RunningTask, prefix string) (*RunningTask, error) {
	prefix = strings.ToLower(prefix)

	for i := range tasks {
		taskID := strings.ToLower(tasks[i].ID)
		if strings.HasPrefix(taskID, prefix) {
			return &tasks[i], nil
		}
	}

	return nil, fmt.Errorf("no task found with ID prefix: %s", prefix)
}
