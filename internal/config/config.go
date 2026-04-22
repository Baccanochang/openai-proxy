package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// DefaultModelMapping holds built-in OpenAI → Anthropic model name mappings.
var DefaultModelMapping = map[string]string{
	"gpt-4":          "claude-sonnet-4-6-20250514",
	"gpt-3.5-turbo":  "claude-sonnet-4-6-20250514",
	"gpt-4o":         "claude-sonnet-4-6-20250514",
	"gpt-4-turbo":    "claude-sonnet-4-6-20250514",
	"gpt-4o-mini":    "claude-haiku-4-5-20251001",
}

// Config holds the proxy server configuration.
type Config struct {
	ListenAddr       string            `yaml:"listen_addr"`
	AnthropicBaseURL string            `yaml:"anthropic_base_url"`
	APIKey           string            `yaml:"api_key"`
	AuthMode         string            `yaml:"auth_mode"`
	LogLevel         string            `yaml:"log_level"`
	ModelMapping     map[string]string `yaml:"model_mapping"`
}

// LoadConfig reads and validates the YAML config from the given path.
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config file: %w", err)
	}

	if err := validateConfig(&cfg); err != nil {
		return nil, err
	}

	// Merge config model mapping with defaults (config overrides defaults)
	for k, v := range DefaultModelMapping {
		if cfg.ModelMapping == nil {
			cfg.ModelMapping = make(map[string]string)
		}
		if _, ok := cfg.ModelMapping[k]; !ok {
			cfg.ModelMapping[k] = v
		}
	}

	return &cfg, nil
}

// ResolveConfigPath returns the config file path relative to the executable directory.
func ResolveConfigPath() string {
	execPath, err := os.Executable()
	if err != nil {
		return "config.yaml"
	}
	return filepath.Join(filepath.Dir(execPath), "config.yaml")
}

func validateConfig(cfg *Config) error {
	if cfg.ListenAddr == "" {
		return fmt.Errorf("missing required field: listen_addr")
	}
	if cfg.AnthropicBaseURL == "" {
		return fmt.Errorf("missing required field: anthropic_base_url")
	}
	cfg.AnthropicBaseURL = strings.TrimRight(cfg.AnthropicBaseURL, "/")

	switch cfg.AuthMode {
	case "", "bearer", "x-api-key":
	default:
		return fmt.Errorf("invalid auth_mode %q, must be one of: bearer, x-api-key", cfg.AuthMode)
	}

	return nil
}
