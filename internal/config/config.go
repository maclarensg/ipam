package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// DatabaseType represents the type of database
type DatabaseType string

const (
	SQLite     DatabaseType = "sqlite"
	PostgreSQL DatabaseType = "postgresql"
)

// Config holds the application configuration
type Config struct {
	Database DatabaseConfig `yaml:"database"`
}

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	Type DatabaseType `yaml:"type"`
	URL  string       `yaml:"url"`
}

// DefaultConfigPath returns the default configuration file path
func DefaultConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".ipam/config.yaml"
	}
	return filepath.Join(home, ".ipam", "config.yaml")
}

// DefaultSQLitePath returns the default SQLite database path
func DefaultSQLitePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".ipam/ipam.db"
	}
	return filepath.Join(home, ".ipam", "ipam.db")
}

// Load loads configuration from file
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &cfg, nil
}

// Save saves configuration to file
func Save(cfg *Config, path string) error {
	// Create directory if it doesn't exist
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// LoadOrDefault loads configuration from file or returns default
func LoadOrDefault(path string) (*Config, error) {
	// Check if config file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		// Check if old SQLite database exists at default location
		oldDBPath := DefaultSQLitePath()
		if _, err := os.Stat(oldDBPath); err == nil {
			// Auto-migrate: create config pointing to existing SQLite DB
			cfg := &Config{
				Database: DatabaseConfig{
					Type: SQLite,
					URL:  oldDBPath,
				},
			}
			// Save the new config
			if err := Save(cfg, path); err != nil {
				return nil, fmt.Errorf("failed to auto-migrate config: %w", err)
			}
			return cfg, nil
		}

		// No config and no old database, return default
		return &Config{
			Database: DatabaseConfig{
				Type: SQLite,
				URL:  DefaultSQLitePath(),
			},
		}, nil
	}

	return Load(path)
}

// LoadFromEnvOrConfig loads configuration from environment variables or config file
// Environment variables take precedence over config file
func LoadFromEnvOrConfig(configPath string) (*Config, error) {
	// Start with config file
	cfg, err := LoadOrDefault(configPath)
	if err != nil {
		return nil, err
	}

	// Override with environment variables if set
	if dbType := os.Getenv("IPAM_DB_TYPE"); dbType != "" {
		cfg.Database.Type = DatabaseType(dbType)
	}

	if dbURL := os.Getenv("IPAM_DB_URL"); dbURL != "" {
		cfg.Database.URL = dbURL
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.Database.Type != SQLite && c.Database.Type != PostgreSQL {
		return fmt.Errorf("invalid database type: %s (must be 'sqlite' or 'postgresql')", c.Database.Type)
	}

	if c.Database.URL == "" {
		return fmt.Errorf("database URL is required")
	}

	return nil
}
