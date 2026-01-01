package anylogicprocessor

import "time"

// ExecutorStateResponse represents the response from the executor /state endpoint
type ExecutorStateResponse struct {
	RunningTasks []RunningTask `json:"runningTasks"`
}

// RunningTask represents a single running task from the executor
type RunningTask struct {
	ID             string `json:"id"`             // Full task UUID
	ModelUUID      string `json:"modelUuid"`      // Model UUID
	ModelVersionID string `json:"modelVersionId"` // Model version ID
}

// GetModelResponse represents the response from the AnyLogic REST API.
// See https://anylogic.help/cloud/api/rest.html#model-object
type GetModelResponse struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// ModelMetadata represents enrichment data to add to log records
type ModelMetadata struct {
	TaskID         string
	ModelUUID      string
	ModelVersionID string
	ModelName      string
	//VersionNumber  int       // Can be fetched with a second request to the anylogic API if we desire
	CachedAt time.Time // When this was cached
}
