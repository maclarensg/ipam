package cmd

import (
	"fmt"
	"ipam/internal/config"
	"ipam/internal/db"
	"os"

	"github.com/spf13/cobra"
)

var (
	configPath string
	database   db.Database
)

// rootCmd represents the base command
var rootCmd = &cobra.Command{
	Use:   "ipam",
	Short: "IPAM - Internet Protocol Address Management",
	Long: `IPAM is a CLI tool for managing IPv4 address allocation across multiple VPCs
using a best-fit allocation algorithm with proper CIDR alignment.

Configuration:
  - Config file: ~/.ipam/config.yaml (or use --config flag)
  - Environment variables: IPAM_DB_TYPE, IPAM_DB_URL (override config file)
  - Use 'ipam setup' to configure database settings`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Skip database initialization for setup command
		if cmd.Name() == "setup" {
			return nil
		}

		// Load configuration
		cfg, err := config.LoadFromEnvOrConfig(configPath)
		if err != nil {
			return fmt.Errorf("failed to load configuration: %w\nRun 'ipam setup' to configure the database", err)
		}

		// Initialize database connection
		database, err = db.NewGorm(cfg)
		if err != nil {
			return fmt.Errorf("failed to initialize database: %w", err)
		}
		return nil
	},
	PersistentPostRunE: func(cmd *cobra.Command, args []string) error {
		// Close database connection
		if database != nil {
			return database.Close()
		}
		return nil
	},
}

// Execute runs the root command
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	defaultConfigPath := config.DefaultConfigPath()
	rootCmd.PersistentFlags().StringVar(&configPath, "config", defaultConfigPath, "Path to configuration file")
}
