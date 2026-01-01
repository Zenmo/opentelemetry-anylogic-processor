package anylogicprocessor

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"go.opentelemetry.io/collector/pdata/pcommon"
	"go.opentelemetry.io/collector/pdata/plog"
	"go.opentelemetry.io/collector/processor"
	"go.uber.org/zap"
)

var taskIDRegex = regexp.MustCompile(`/u([0-9a-fA-F]{8})/`)

type anylogicProcessor struct {
	logger         *zap.Logger
	config         *Config
	executorClient *AnyLogicExecutorClient
	apiClient      *AnyLogicCloudClient
	cache          *Cache
}

// newProcessor creates a new instance of the AnyLogic processor.
func newProcessor(set processor.Settings, config *Config) *anylogicProcessor {
	cache := NewCache(config.CacheTTL, config.CacheMaxSize)
	cache.Start()

	return &anylogicProcessor{
		logger:         set.Logger,
		config:         config,
		executorClient: NewAnyLogicExecutorClient(config.ExecutorBaseURL, config.Timeout),
		apiClient:      NewAnyLogicCloudClient(config.APIBaseURL, config.APIKey, config.Timeout),
		cache:          cache,
	}
}

// Shutdown gracefully shuts down the processor
func (p *anylogicProcessor) Shutdown(ctx context.Context) error {
	p.cache.Stop()
	return nil
}

// processLogs processes log records and enriches them with AnyLogic metadata
func (p *anylogicProcessor) processLogs(ctx context.Context, ld plog.Logs) (plog.Logs, error) {
	// Iterate through all resource logs
	for i := 0; i < ld.ResourceLogs().Len(); i++ {
		resourceLogs := ld.ResourceLogs().At(i)

		// Iterate through all scope logs
		for j := 0; j < resourceLogs.ScopeLogs().Len(); j++ {
			scopeLogs := resourceLogs.ScopeLogs().At(j)

			// Iterate through all log records
			for k := 0; k < scopeLogs.LogRecords().Len(); k++ {
				logRecord := scopeLogs.LogRecords().At(k)
				p.enrichLogRecord(ctx, logRecord)
			}
		}
	}

	return ld, nil
}

// enrichLogRecord enriches a single log record with AnyLogic metadata
func (p *anylogicProcessor) enrichLogRecord(ctx context.Context, logRecord plog.LogRecord) {
	// Extract file path attribute
	filePath, ok := logRecord.Attributes().Get("log.file.path")
	if !ok || filePath.Type() != pcommon.ValueTypeStr {
		// Skip logs without file path (normal for non-file logs)
		return
	}

	// Extract 8-hex-digit task ID from path
	taskID := extractTaskID(filePath.Str())
	if taskID == "" {
		p.logger.Debug("Failed to extract task ID from path", zap.String("path", filePath.Str()))
		return
	}

	// Check cache or fetch metadata
	metadata, ok := p.cache.Get(taskID)
	if !ok {
		var err error
		metadata, err = p.fetchMetadata(ctx, taskID)
		if err != nil {
			p.logger.Warn("Failed to fetch metadata",
				zap.String("task_id", taskID),
				zap.Error(err))
			// Cache as empty to avoid repeated failures for the same taskID
			p.cache.SetEmpty(taskID)
			return
		}
		p.cache.Set(taskID, metadata)
	}

	// If metadata is nil (empty value in cache), skip enrichment
	if metadata == nil {
		return
	}

	// Enrich log record with metadata
	logRecord.Attributes().PutStr("anylogic.task.id", metadata.TaskID)
	logRecord.Attributes().PutStr("anylogic.model.uuid", metadata.ModelUUID)
	logRecord.Attributes().PutStr("anylogic.model.version.id", metadata.ModelVersionID)
	logRecord.Attributes().PutStr("anylogic.model.name", metadata.ModelName)
}

// extractTaskID extracts the 8-hex-digit task ID from a file path
func extractTaskID(path string) string {
	matches := taskIDRegex.FindStringSubmatch(path)
	if len(matches) < 2 {
		return ""
	}
	return strings.ToLower(matches[1])
}

// fetchMetadata queries the executor and API to get metadata for a task ID
func (p *anylogicProcessor) fetchMetadata(ctx context.Context, taskID string) (*ModelMetadata, error) {
	// Query executor for running tasks
	state, err := p.executorClient.GetRunningTasks(ctx)
	if err != nil {
		return nil, fmt.Errorf("executor query failed: %w", err)
	}

	// Find task by ID prefix
	task, err := p.executorClient.FindTaskByIDPrefix(state.RunningTasks, taskID)
	if err != nil {
		return nil, fmt.Errorf("task not found: %w", err)
	}

	// Query API for model metadata
	modelData, err := p.apiClient.GetModelMetadata(ctx, task.ModelUUID)
	if err != nil {
		return nil, fmt.Errorf("API query failed: %w", err)
	}

	// Build metadata
	return &ModelMetadata{
		TaskID:         task.ID,
		ModelUUID:      task.ModelUUID,
		ModelVersionID: task.ModelVersionID,
		ModelName:      modelData.Name,
		CachedAt:       time.Now(),
	}, nil
}
