package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSave(t *testing.T) {
	// Create temp directory
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	// Create config
	cfg := &Config{
		Database: DatabaseConfig{
			Type: PostgreSQL,
			URL:  "postgresql://user:pass@localhost:5432/ipam",
		},
	}

	// Save config
	if err := Save(cfg, configPath); err != nil {
		t.Fatalf("Failed to save config: %v", err)
	}

	// Load config
	loaded, err := Load(configPath)
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	// Verify
	if loaded.Database.Type != PostgreSQL {
		t.Errorf("Expected type %s, got %s", PostgreSQL, loaded.Database.Type)
	}
	if loaded.Database.URL != cfg.Database.URL {
		t.Errorf("Expected URL %s, got %s", cfg.Database.URL, loaded.Database.URL)
	}
}

func TestLoadOrDefault(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	// Load non-existent config (should return default)
	cfg, err := LoadOrDefault(configPath)
	if err != nil {
		t.Fatalf("Failed to load default config: %v", err)
	}

	if cfg.Database.Type != SQLite {
		t.Errorf("Expected default type %s, got %s", SQLite, cfg.Database.Type)
	}
}

func TestLoadFromEnvOrConfig(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	// Create config file
	cfg := &Config{
		Database: DatabaseConfig{
			Type: SQLite,
			URL:  "/tmp/test.db",
		},
	}
	if err := Save(cfg, configPath); err != nil {
		t.Fatalf("Failed to save config: %v", err)
	}

	// Set environment variables
	os.Setenv("IPAM_DB_TYPE", "postgresql")
	os.Setenv("IPAM_DB_URL", "postgresql://localhost/test")
	defer func() {
		os.Unsetenv("IPAM_DB_TYPE")
		os.Unsetenv("IPAM_DB_URL")
	}()

	// Load with env override
	loaded, err := LoadFromEnvOrConfig(configPath)
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	// Env should override config file
	if loaded.Database.Type != PostgreSQL {
		t.Errorf("Expected type %s from env, got %s", PostgreSQL, loaded.Database.Type)
	}
	if loaded.Database.URL != "postgresql://localhost/test" {
		t.Errorf("Expected URL from env, got %s", loaded.Database.URL)
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
	}{
		{
			name: "valid sqlite",
			config: Config{
				Database: DatabaseConfig{
					Type: SQLite,
					URL:  "/tmp/test.db",
				},
			},
			wantErr: false,
		},
		{
			name: "valid postgresql",
			config: Config{
				Database: DatabaseConfig{
					Type: PostgreSQL,
					URL:  "postgresql://localhost/test",
				},
			},
			wantErr: false,
		},
		{
			name: "invalid type",
			config: Config{
				Database: DatabaseConfig{
					Type: "mysql",
					URL:  "localhost",
				},
			},
			wantErr: true,
		},
		{
			name: "empty url",
			config: Config{
				Database: DatabaseConfig{
					Type: SQLite,
					URL:  "",
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestDefaultConfigPath(t *testing.T) {
	path := DefaultConfigPath()

	// Should end with .ipam/config.yaml
	expectedSuffix := filepath.Join(".ipam", "config.yaml")
	if !filepath.IsAbs(path) {
		// If UserHomeDir failed, returns relative path
		if path != expectedSuffix {
			t.Errorf("Expected path to be %s when home dir unavailable, got %s", expectedSuffix, path)
		}
	} else {
		// Normal case - should be absolute path ending with .ipam/config.yaml
		if !filepath.IsAbs(path) {
			t.Error("Expected absolute path")
		}
		base := filepath.Base(path)
		if base != "config.yaml" {
			t.Errorf("Expected filename config.yaml, got %s", base)
		}
	}
}

func TestLoad_FileNotFound(t *testing.T) {
	_, err := Load("/nonexistent/path/to/config.yaml")
	if err == nil {
		t.Error("Expected error for non-existent file")
	}
}

func TestLoad_InvalidYAML(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "invalid.yaml")

	// Create file with invalid YAML
	invalidYAML := "invalid: yaml: content: ["
	if err := os.WriteFile(configPath, []byte(invalidYAML), 0644); err != nil {
		t.Fatalf("Failed to create invalid YAML file: %v", err)
	}

	_, err := Load(configPath)
	if err == nil {
		t.Error("Expected error for invalid YAML")
	}
}

func TestDefaultSQLitePath(t *testing.T) {
	path := DefaultSQLitePath()

	// Should end with .ipam/ipam.db
	expectedSuffix := filepath.Join(".ipam", "ipam.db")
	if !filepath.IsAbs(path) {
		// If UserHomeDir failed, returns relative path
		if path != expectedSuffix {
			t.Errorf("Expected path to be %s when home dir unavailable, got %s", expectedSuffix, path)
		}
	} else {
		// Normal case - should be absolute path ending with .ipam/ipam.db
		base := filepath.Base(path)
		if base != "ipam.db" {
			t.Errorf("Expected filename ipam.db, got %s", base)
		}
	}
}
