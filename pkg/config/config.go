package config

import (
	"encoding/json"
	"fmt"
	"os"
)

// Config holds all application configuration
type Config struct {
	Server    ServerConfig     `json:"server"`
	Postgres  PostgresConfig   `json:"postgres"`
	Redis     RedisConfig      `json:"redis"`
	TestMode  TestModeConfig   `json:"test_mode"`
	Logging   LoggingConfig    `json:"logging"`
	Exchanges []ExchangeConfig `json:"exchanges"`
}

// ServerConfig holds HTTP server settings
type ServerConfig struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

// PostgresConfig holds PostgreSQL connection settings
type PostgresConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	Database string `json:"database"`
}

// RedisConfig holds Redis connection settings
type RedisConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Password string `json:"password"`
}

// TestModeConfig holds settings for test mode
type TestModeConfig struct {
	Enabled bool                `json:"enabled"`
	TestGen TestGeneratorConfig `json:"test_generator"`
}

// TestGeneratorConfig holds settings for test data generator
type TestGeneratorConfig struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

// ExchangeConfig holds settings for live exchange connections
type ExchangeConfig struct {
	Name string `json:"name"`
	Host string `json:"host"`
	Port int    `json:"port"`
}

// LoggingConfig holds logging settings
type LoggingConfig struct {
	Level  string `json:"level"`  // "debug", "info", "warn", "error"
	Format string `json:"format"` // "json" or "text"
}

// LoadConfig loads configuration from a JSON file
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	config.setDefaults()

	if err := config.validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return &config, nil
}

// setDefaults sets default values for optional fields
func (c *Config) setDefaults() {
	if c.Server.Host == "" {
		c.Server.Host = "localhost"
	}
	if c.Server.Port == 0 {
		c.Server.Port = 8080
	}
	if c.Logging.Level == "" {
		c.Logging.Level = "info"
	}
	if c.Logging.Format == "" {
		c.Logging.Format = "text"
	}
	if c.Redis.Host == "" {
		c.Redis.Host = "localhost"
	}
	if c.Redis.Port == 0 {
		c.Redis.Port = 6379
	}
}

// validate checks if the configuration is valid
func (c *Config) validate() error {
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", c.Server.Port)
	}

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

	if c.TestMode.Enabled {
		if c.TestMode.TestGen.Host == "" {
			return fmt.Errorf("test generator host is required in test mode")
		}
		if c.TestMode.TestGen.Port <= 0 || c.TestMode.TestGen.Port > 65535 {
			return fmt.Errorf("invalid test generator port: %d", c.TestMode.TestGen.Port)
		}
	} else {
		if len(c.Exchanges) == 0 {
			return fmt.Errorf("at least one exchange is required in live mode")
		}
		for i, ex := range c.Exchanges {
			if ex.Host == "" {
				return fmt.Errorf("exchange[%d]: host is required", i)
			}
			if ex.Port <= 0 || ex.Port > 65535 {
				return fmt.Errorf("exchange[%d]: invalid port: %d", i, ex.Port)
			}
		}
	}

	return nil
}

// GetServerAddr returns the HTTP server address as "host:port"
func (c *Config) GetServerAddr() string {
	return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.Port)
}

// GetPostgresConnectionString returns the PostgreSQL connection string
func (c *Config) GetPostgresConnectionString() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		c.Postgres.Host, c.Postgres.Port, c.Postgres.User, c.Postgres.Password, c.Postgres.Database,
	)
}

// GetRedisAddr returns the Redis address (host:port)
func (c *Config) GetRedisAddr() string {
	return fmt.Sprintf("%s:%d", c.Redis.Host, c.Redis.Port)
}

// IsTestModeEnabled checks if the test mode is enabled
func (c *Config) IsTestModeEnabled() bool {
	return c.TestMode.Enabled
}
