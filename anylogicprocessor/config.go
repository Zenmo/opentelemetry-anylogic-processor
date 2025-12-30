package anylogicprocessor

import (
	"go.opentelemetry.io/collector/component"
)

// Config defines configuration for the AnyLogic processor.
type Config struct {
	// Add configuration fields here as needed
}

var _ component.Config = (*Config)(nil)

// Validate checks if the processor configuration is valid.
func (cfg *Config) Validate() error {
	return nil
}
