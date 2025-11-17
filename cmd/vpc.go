package cmd

import (
	"fmt"
	"ipam/internal/ipam"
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
	Use:   "create <cidr> <name>",
	Short: "Create a new VPC",
	Long:  `Create a new VPC with the specified CIDR notation and name`,
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		cidr := args[0]
		name := args[1]

		// Validate CIDR
		if err := ipam.ValidateCIDR(cidr); err != nil {
			return fmt.Errorf("invalid CIDR: %w", err)
		}

		// Calculate IP range
		start, end, err := ipam.CalculateIPRange(cidr)
		if err != nil {
			return err
		}

		// Calculate total IPs
		totalIPs := end - start + 1

		// Create VPC
		vpc := &models.VPC{
			Name:     name,
			CIDR:     cidr,
			IPStart:  start,
			IPEnd:    end,
			TotalIPs: totalIPs,
		}

		if err := database.CreateVPC(vpc); err != nil {
			return err
		}

		fmt.Printf("✓ VPC '%s' created: %s (%s IPs)\n", name, cidr, formatNumber(totalIPs))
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
		fmt.Printf("%-15s %-18s %-12s %-12s %-12s\n",
			"NAME", "CIDR", "TOTAL IPs", "USED IPs", "UTILIZATION")
		fmt.Println(strings.Repeat("-", 75))

		// Get stats for each VPC and print
		for _, vpc := range vpcs {
			stats, err := database.GetVPCWithStats(vpc.Name)
			if err != nil {
				return err
			}

			fmt.Printf("%-15s %-18s %-12s %-12s %.2f%%\n",
				vpc.Name,
				vpc.CIDR,
				formatNumber(vpc.TotalIPs),
				formatNumber(stats.UsedIPs),
				stats.Utilization,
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

		fmt.Printf("VPC: %s (%s)\n", stats.Name, stats.CIDR)
		fmt.Println(strings.Repeat("=", 60))
		fmt.Printf("Total IPs:      %s\n", formatNumber(stats.TotalIPs))
		fmt.Printf("Allocated IPs:  %s (%.2f%%)\n", formatNumber(stats.UsedIPs), stats.Utilization)
		fmt.Printf("Available IPs:  %s (%.2f%%)\n", formatNumber(stats.AvailableIPs), 100-stats.Utilization)
		fmt.Printf("IP Range:       %s - %s\n", ipam.IntToIP(stats.IPStart), ipam.IntToIP(stats.IPEnd))
		fmt.Printf("Created:        %s\n", stats.CreatedAt.Format("2006-01-02 15:04:05"))

		return nil
	},
}

var vpcDeleteCmd = &cobra.Command{
	Use:   "delete <name>",
	Short: "Delete a VPC",
	Long:  `Delete a VPC (only if no subnets exist)`,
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
