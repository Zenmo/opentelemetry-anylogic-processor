package anylogicprocessor

import (
	"errors"
	"time"

	"go.opentelemetry.io/collector/component"
)

// Config defines configuration for the AnyLogic processor.
type Config struct {
	// Executor API configuration
	ExecutorBaseURL string `mapstructure:"executor_base_url"`

	// AnyLogic REST API configuration
	APIBaseURL string `mapstructure:"api_base_url"`
	APIKey     string `mapstructure:"api_key"`

	// HTTP client configuration
	Timeout time.Duration `mapstructure:"timeout"`

	// Cache configuration
	CacheTTL     time.Duration `mapstructure:"cache_ttl"`
	CacheMaxSize int           `mapstructure:"cache_max_size"`
}

var _ component.Config = (*Config)(nil)

// Validate checks if the processor configuration is valid.
func (cfg *Config) Validate() error {
	if cfg.ExecutorBaseURL == "" {
		return errors.New("executor_base_url is required")
	}
	if cfg.APIBaseURL == "" {
		return errors.New("api_base_url is required")
	}
	if cfg.APIKey == "" {
		return errors.New("api_key is required")
	}
	if cfg.Timeout <= 0 {
		return errors.New("timeout must be positive")
	}
	if cfg.CacheTTL <= 0 {
		return errors.New("cache_ttl must be positive")
	}
	if cfg.CacheMaxSize <= 0 {
		return errors.New("cache_max_size must be positive")
	}
	return nil
}
