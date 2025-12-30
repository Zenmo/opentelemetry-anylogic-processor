package anylogicprocessor

import "time"

// ExecutorStateResponse represents the response from the executor /state endpoint
type ExecutorStateResponse struct {
	RunningTasks []RunningTask `json:"runningTasks"`
}

// RunningTask represents a single running task from the executor
type RunningTask struct {
	ID             string `json:"id"`              // Full task UUID
	ModelUUID      string `json:"modelUuid"`       // Model UUID
	ModelVersionID string `json:"modelVersionId"`  // Model version ID
}

// APIModelResponse represents the response from the AnyLogic REST API
type APIModelResponse struct {
	Name           string `json:"name"`            // Model name
	VersionCounter int    `json:"versionCounter"`  // Version counter
}

// ModelMetadata represents enrichment data to add to log records
type ModelMetadata struct {
	TaskID         string    // 8-hex-digit task ID prefix
	ModelUUID      string    // Model UUID
	ModelVersionID string    // Model version ID
	ModelName      string    // Model name
	VersionCounter int       // Version counter
	CachedAt       time.Time // When this was cached
}
