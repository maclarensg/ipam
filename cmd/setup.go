package cmd

import (
	"bufio"
	"fmt"
	"ipam/internal/config"
	"ipam/internal/db"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var setupCmd = &cobra.Command{
	Use:   "setup",
	Short: "Configure IPAM database settings",
	Long: `Interactive wizard to configure database settings for IPAM.

This command will guide you through setting up your database configuration,
including database type (SQLite or PostgreSQL) and connection details.

The configuration will be saved to ~/.ipam/config.yaml by default.`,
	RunE: runSetup,
}

func init() {
	rootCmd.AddCommand(setupCmd)
}

func runSetup(cmd *cobra.Command, args []string) error {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("╔════════════════════════════════════════════════════╗")
	fmt.Println("║  IPAM Database Configuration Setup                 ║")
	fmt.Println("╚════════════════════════════════════════════════════╝")
	fmt.Println()

	// Database Type Selection
	fmt.Println("Select database type:")
	fmt.Println("  1) SQLite (default, file-based)")
	fmt.Println("  2) PostgreSQL")
	fmt.Println()
	fmt.Print("Enter choice [1]: ")

	choiceStr, _ := reader.ReadString('\n')
	choiceStr = strings.TrimSpace(choiceStr)
	if choiceStr == "" {
		choiceStr = "1"
	}

	var cfg config.Config

	switch choiceStr {
	case "1":
		cfg.Database.Type = config.SQLite
		fmt.Println()
		fmt.Printf("Enter SQLite database file path [%s]: ", config.DefaultSQLitePath())
		dbPath, _ := reader.ReadString('\n')
		dbPath = strings.TrimSpace(dbPath)
		if dbPath == "" {
			dbPath = config.DefaultSQLitePath()
		}
		cfg.Database.URL = dbPath

	case "2":
		cfg.Database.Type = config.PostgreSQL
		fmt.Println()
		fmt.Println("Enter PostgreSQL connection string.")
		fmt.Println("Format: postgresql://username:password@hostname:port/database")
		fmt.Println("Example: postgresql://postgres:postgres@localhost:5432/ipam")
		fmt.Println()
		fmt.Print("Connection string: ")
		connStr, _ := reader.ReadString('\n')
		connStr = strings.TrimSpace(connStr)
		if connStr == "" {
			return fmt.Errorf("PostgreSQL connection string is required")
		}
		cfg.Database.URL = connStr

	default:
		return fmt.Errorf("invalid choice: %s", choiceStr)
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}

	// Test database connection
	fmt.Println()
	fmt.Println("Testing database connection...")
	testDB, err := db.NewGorm(&cfg)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	testDB.Close()
	fmt.Println("✓ Database connection successful")

	// Save configuration
	fmt.Println()
	fmt.Printf("Save configuration to %s? [Y/n]: ", configPath)
	confirm, _ := reader.ReadString('\n')
	confirm = strings.TrimSpace(strings.ToLower(confirm))

	if confirm == "n" || confirm == "no" {
		fmt.Println("Configuration not saved.")
		return nil
	}

	if err := config.Save(&cfg, configPath); err != nil {
		return fmt.Errorf("failed to save configuration: %w", err)
	}

	fmt.Println()
	fmt.Println("╔════════════════════════════════════════════════════╗")
	fmt.Println("║  Configuration saved successfully!                 ║")
	fmt.Println("╚════════════════════════════════════════════════════╝")
	fmt.Println()
	fmt.Printf("Configuration file: %s\n", configPath)
	fmt.Printf("Database type: %s\n", cfg.Database.Type)
	fmt.Printf("Database URL: %s\n", cfg.Database.URL)
	fmt.Println()
	fmt.Println("You can now use IPAM commands:")
	fmt.Println("  ipam vpc create <name>")
	fmt.Println("  ipam pool create --vpc <vpc> --cidr <cidr> --name <name>")
	fmt.Println("  ipam subnet allocate --vpc <vpc> --pool <pool> --prefix <prefix> --name <name>")
	fmt.Println()
	fmt.Println("Tip: You can override the configuration using environment variables:")
	fmt.Println("  export IPAM_DB_TYPE=postgresql")
	fmt.Println("  export IPAM_DB_URL=postgresql://user:pass@host:port/db")

	return nil
}
