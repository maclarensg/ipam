package cmd

import (
	"fmt"
	"ipam/internal/models"
	"strings"

	"github.com/spf13/cobra"
)

var vpcCmd = &cobra.Command{
	Use:   "vpc",
	Short: "Manage VPCs",
	Long:  `Create, list, show, and delete Virtual Private Clouds (VPCs)`,
}

var vpcCreateCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create a new VPC",
	Long:  `Create a new VPC that can contain multiple IP pools`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		// Create VPC
		vpc := &models.VPC{
			Name: name,
		}

		if err := database.CreateVPC(vpc); err != nil {
			return err
		}

		fmt.Printf("✓ VPC '%s' created\n", name)
		fmt.Printf("ℹ  Use 'ipam pool create --vpc %s --cidr <cidr> --name <pool-name>' to add IP pools\n", name)
		return nil
	},
}

var vpcListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all VPCs",
	Long:  `List all VPCs with basic information`,
	RunE: func(cmd *cobra.Command, args []string) error {
		vpcs, err := database.ListVPCs()
		if err != nil {
			return err
		}

		if len(vpcs) == 0 {
			fmt.Println("No VPCs found")
			return nil
		}

		// Print header
		fmt.Printf("%-15s %-10s %-12s %-12s %-12s %-20s\n",
			"NAME", "POOLS", "TOTAL IPs", "USED IPs", "UTILIZATION", "CREATED")
		fmt.Println(strings.Repeat("-", 85))

		// Get stats for each VPC and print
		for _, vpc := range vpcs {
			stats, err := database.GetVPCWithStats(vpc.Name)
			if err != nil {
				return err
			}

			fmt.Printf("%-15s %-10d %-12s %-12s %.2f%% %-20s\n",
				vpc.Name,
				stats.PoolCount,
				formatNumber(stats.TotalIPs),
				formatNumber(stats.UsedIPs),
				stats.Utilization,
				vpc.CreatedAt.Format("2006-01-02 15:04:05"),
			)
		}

		return nil
	},
}

var vpcShowCmd = &cobra.Command{
	Use:   "show <name>",
	Short: "Show detailed VPC information",
	Long:  `Show detailed information about a specific VPC`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		stats, err := database.GetVPCWithStats(name)
		if err != nil {
			return err
		}

		fmt.Printf("VPC: %s\n", stats.Name)
		fmt.Println(strings.Repeat("=", 60))
		fmt.Printf("Pools:          %d\n", stats.PoolCount)
		fmt.Printf("Total IPs:      %s\n", formatNumber(stats.TotalIPs))
		fmt.Printf("Allocated IPs:  %s (%.2f%%)\n", formatNumber(stats.UsedIPs), stats.Utilization)
		fmt.Printf("Available IPs:  %s (%.2f%%)\n", formatNumber(stats.AvailableIPs), 100-stats.Utilization)
		fmt.Printf("Created:        %s\n", stats.CreatedAt.Format("2006-01-02 15:04:05"))

		// Show pools if any exist
		pools, err := database.ListPoolsByVPC(name)
		if err != nil {
			return err
		}

		if len(pools) > 0 {
			fmt.Println("\nPools:")
			fmt.Printf("  %-15s %-18s %-12s\n", "NAME", "CIDR", "TOTAL IPs")
			fmt.Printf("  %s\n", strings.Repeat("-", 50))
			for _, pool := range pools {
				fmt.Printf("  %-15s %-18s %-12s\n",
					pool.Name, pool.CIDR, formatNumber(pool.TotalIPs))
			}
		} else {
			fmt.Printf("\nℹ  No pools found. Use 'ipam pool create --vpc %s --cidr <cidr> --name <pool-name>' to add pools.\n", name)
		}

		return nil
	},
}

var vpcDeleteCmd = &cobra.Command{
	Use:   "delete <name>",
	Short: "Delete a VPC",
	Long:  `Delete a VPC (only if no pools exist)`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		if err := database.DeleteVPC(name); err != nil {
			return err
		}

		fmt.Printf("✓ VPC '%s' deleted\n", name)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(vpcCmd)
	vpcCmd.AddCommand(vpcCreateCmd)
	vpcCmd.AddCommand(vpcListCmd)
	vpcCmd.AddCommand(vpcShowCmd)
	vpcCmd.AddCommand(vpcDeleteCmd)
}

// formatNumber formats a number with thousand separators
func formatNumber(n uint32) string {
	str := fmt.Sprintf("%d", n)
	if len(str) <= 3 {
		return str
	}

	var result []rune
	for i, digit := range str {
		if i > 0 && (len(str)-i)%3 == 0 {
			result = append(result, ',')
		}
		result = append(result, digit)
	}
	return string(result)
}
