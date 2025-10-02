package config

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// Config holds all application configuration
type Config struct {
	Postgres PostgresConfig `json:"postgres"`
	TestMode TestModeConfig `json:"test_mode"`
	Server   ServerConfig   `json:"server"`
	Logging  LoggingConfig  `json:"logging"`
}

// PostgresConfig holds PostgreSQL connection settings
type PostgresConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	Database string `json:"database"`
}

// TestModeConfig holds settings for test mode
type TestModeConfig struct {
	Enabled    bool              `json:"enabled"`
	Generators []GeneratorConfig `json:"generators"`
}

// GeneratorConfig holds settings for a test mode generator
type GeneratorConfig struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

// ServerConfig holds HTTP server settings
type ServerConfig struct {
	Host         string        `json:"host"`
	Port         int           `json:"port"`
	ReadTimeout  time.Duration `json:"read_timeout"`
	WriteTimeout time.Duration `json:"write_timeout"`
}

// LoggingConfig holds logging settings
type LoggingConfig struct {
	Level  string `json:"level"`  // "debug", "info", "warn", "error"
	Format string `json:"format"` // "json" or "text"
}

// LoadConfig loads configuration from a JSON file
func LoadConfig(path string) (*Config, error) {
	// Read file
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Parse JSON
	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// Validate
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return &config, nil
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	// Postgres validation
	if c.Postgres.Host == "" {
		return fmt.Errorf("postgres host is required")
	}
	if c.Postgres.Port <= 0 || c.Postgres.Port > 65535 {
		return fmt.Errorf("invalid postgres port: %d", c.Postgres.Port)
	}
	if c.Postgres.User == "" {
		return fmt.Errorf("postgres user is required")
	}
	if c.Postgres.Database == "" {
		return fmt.Errorf("postgres database is required")
	}

	// Server validation
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", c.Server.Port)
	}

	// Test mode validation
	if c.TestMode.Enabled {
		if len(c.TestMode.Generators) == 0 {
			return fmt.Errorf("at least one generator is required in test mode")
		}
		for i, gen := range c.TestMode.Generators {
			if gen.Host == "" {
				return fmt.Errorf("generator[%d]: host is required", i)
			}
			if gen.Port <= 0 || gen.Port > 65535 {
				return fmt.Errorf("generator[%d]: invalid port: %d", i, gen.Port)
			}
		}
	}

	return nil
}

// GetPostgresConnectionString returns the PostgreSQL connection string
func (c *PostgresConfig) GetConnectionString() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s",
		c.Host, c.Port, c.User, c.Password, c.Database,
	)
}

// GetServerAddr returns the HTTP server address as "host:port"
func (c *ServerConfig) GetAddr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

// IsTestModeEnabled checks if the test mode is enabled
func (c *Config) IsTestModeEnabled() bool {
	return c.TestMode.Enabled
}
