package cmd

import (
	"fmt"
	"ipam/internal/db"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var (
	dbPath   string
	database *db.Database
)

// rootCmd represents the base command
var rootCmd = &cobra.Command{
	Use:   "ipam",
	Short: "IPAM - Internet Protocol Address Management",
	Long: `IPAM is a CLI tool for managing IPv4 address allocation across multiple VPCs
using a best-fit allocation algorithm with proper CIDR alignment.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Initialize database connection
		var err error
		database, err = db.New(dbPath)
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
	// Default database path
	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = "."
	}
	defaultDBPath := filepath.Join(homeDir, ".ipam", "ipam.db")

	rootCmd.PersistentFlags().StringVar(&dbPath, "db", defaultDBPath, "Path to SQLite database file")
}
