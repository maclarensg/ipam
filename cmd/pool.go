package cmd

import (
	"fmt"
	"ipam/internal/ipam"
	"ipam/internal/models"
	"strings"

	"github.com/spf13/cobra"
)

var poolCmd = &cobra.Command{
	Use:   "pool",
	Short: "Manage IP pools",
	Long:  `Create, list, show, and delete IP pools within VPCs`,
}

var poolCreateCmd = &cobra.Command{
	Use:   "create --vpc <vpc-name> --cidr <cidr> --name <pool-name>",
	Short: "Create a new IP pool",
	Long:  `Create a new IP pool with the specified CIDR notation within a VPC`,
	RunE: func(cmd *cobra.Command, args []string) error {
		vpcName, _ := cmd.Flags().GetString("vpc")
		cidr, _ := cmd.Flags().GetString("cidr")
		poolName, _ := cmd.Flags().GetString("name")

		// Validate flags
		if vpcName == "" {
			return fmt.Errorf("--vpc flag is required")
		}
		if cidr == "" {
			return fmt.Errorf("--cidr flag is required")
		}
		if poolName == "" {
			return fmt.Errorf("--name flag is required")
		}

		// Validate CIDR
		if err := ipam.ValidateCIDR(cidr); err != nil {
			return fmt.Errorf("invalid CIDR: %w", err)
		}

		// Get VPC
		vpc, err := database.GetVPCByName(vpcName)
		if err != nil {
			return err
		}

		// Calculate IP range
		start, end, err := ipam.CalculateIPRange(cidr)
		if err != nil {
			return err
		}

		// Calculate total IPs
		totalIPs := end - start + 1

		// Create Pool
		pool := &models.Pool{
			VPCID:    vpc.ID,
			Name:     poolName,
			CIDR:     cidr,
			IPStart:  start,
			IPEnd:    end,
			TotalIPs: totalIPs,
		}

		if err := database.CreatePool(pool); err != nil {
			return err
		}

		fmt.Printf("✓ Pool '%s' created: %s (%s IPs) in VPC '%s'\n", poolName, cidr, formatNumber(totalIPs), vpcName)
		return nil
	},
}

var poolListCmd = &cobra.Command{
	Use:   "list --vpc <vpc-name>",
	Short: "List all pools in a VPC",
	Long:  `List all IP pools in a specific VPC`,
	RunE: func(cmd *cobra.Command, args []string) error {
		vpcName, _ := cmd.Flags().GetString("vpc")
		if vpcName == "" {
			return fmt.Errorf("--vpc flag is required")
		}

		pools, err := database.ListPoolsByVPC(vpcName)
		if err != nil {
			return err
		}

		if len(pools) == 0 {
			fmt.Printf("No pools found in VPC '%s'\n", vpcName)
			return nil
		}

		// Print header
		fmt.Printf("%-15s %-18s %-12s %-20s\n",
			"NAME", "CIDR", "TOTAL IPs", "CREATED")
		fmt.Println(strings.Repeat("-", 70))

		// Print pools
		for _, pool := range pools {
			fmt.Printf("%-15s %-18s %-12s %-20s\n",
				pool.Name,
				pool.CIDR,
				formatNumber(pool.TotalIPs),
				pool.CreatedAt.Format("2006-01-02 15:04:05"),
			)
		}

		return nil
	},
}

var poolShowCmd = &cobra.Command{
	Use:   "show --vpc <vpc-name> --name <pool-name>",
	Short: "Show detailed pool information",
	Long:  `Show detailed information about a specific IP pool`,
	RunE: func(cmd *cobra.Command, args []string) error {
		vpcName, _ := cmd.Flags().GetString("vpc")
		poolName, _ := cmd.Flags().GetString("name")

		if vpcName == "" {
			return fmt.Errorf("--vpc flag is required")
		}
		if poolName == "" {
			return fmt.Errorf("--name flag is required")
		}

		stats, err := database.GetPoolWithStats(vpcName, poolName)
		if err != nil {
			return err
		}

		fmt.Printf("Pool: %s (%s)\n", stats.Name, stats.CIDR)
		fmt.Println(strings.Repeat("=", 60))
		fmt.Printf("VPC:            %s\n", vpcName)
		fmt.Printf("Total IPs:      %s\n", formatNumber(stats.TotalIPs))
		fmt.Printf("Allocated IPs:  %s (%.2f%%)\n", formatNumber(stats.UsedIPs), stats.Utilization)
		fmt.Printf("Available IPs:  %s (%.2f%%)\n", formatNumber(stats.AvailableIPs), 100-stats.Utilization)
		fmt.Printf("IP Range:       %s - %s\n", ipam.IntToIP(stats.IPStart), ipam.IntToIP(stats.IPEnd))
		fmt.Printf("Created:        %s\n", stats.CreatedAt.Format("2006-01-02 15:04:05"))

		return nil
	},
}

var (
	poolDeleteForce bool
	poolDeleteYes   bool
)

var poolDeleteCmd = &cobra.Command{
	Use:   "delete --vpc <vpc-name> --name <pool-name>",
	Short: "Delete a pool",
	Long: `Delete an IP pool

By default, pool can only be deleted if no subnets exist.
Use --force to delete pool along with all its subnets (requires --yes flag).`,
	RunE: func(cmd *cobra.Command, args []string) error {
		vpcName, _ := cmd.Flags().GetString("vpc")
		poolName, _ := cmd.Flags().GetString("name")

		if vpcName == "" {
			return fmt.Errorf("--vpc flag is required")
		}
		if poolName == "" {
			return fmt.Errorf("--name flag is required")
		}

		if poolDeleteForce {
			return forceDeletePool(vpcName, poolName, poolDeleteYes)
		}

		if err := database.DeletePool(vpcName, poolName); err != nil {
			return err
		}

		fmt.Printf("✓ Pool '%s' deleted from VPC '%s'\n", poolName, vpcName)
		return nil
	},
}

func forceDeletePool(vpcName, poolName string, confirmed bool) error {
	// Get pool stats to show what will be deleted
	stats, err := database.GetPoolWithStats(vpcName, poolName)
	if err != nil {
		return err
	}

	// Count subnets
	subnets, err := database.ListSubnetsByPool(vpcName, poolName)
	if err != nil {
		return err
	}

	totalSubnets := len(subnets)

	// Show warning
	fmt.Printf("⚠️  WARNING: Force delete pool '%s' in VPC '%s'\n", poolName, vpcName)
	fmt.Printf("   This will permanently delete:\n")
	fmt.Printf("   • %d subnet(s)\n", totalSubnets)
	fmt.Printf("   • %s used IPs\n", formatNumber(stats.UsedIPs))
	fmt.Println()

	// Require --yes flag for confirmation
	if !confirmed {
		return fmt.Errorf("--force requires --yes flag to confirm cascade delete. This action cannot be undone!")
	}

	// Delete all subnets
	for _, subnet := range subnets {
		if err := database.DeleteSubnet(vpcName, subnet.Name); err != nil {
			return fmt.Errorf("failed to delete subnet '%s': %w", subnet.Name, err)
		}
	}

	// Delete the pool
	if err := database.DeletePool(vpcName, poolName); err != nil {
		return fmt.Errorf("failed to delete pool: %w", err)
	}

	fmt.Printf("✓ Pool '%s' and all its subnets deleted from VPC '%s'\n", poolName, vpcName)
	fmt.Printf("  • Deleted %d subnet(s)\n", totalSubnets)
	fmt.Printf("  • Freed %s IPs\n", formatNumber(stats.UsedIPs))

	return nil
}

func init() {
	rootCmd.AddCommand(poolCmd)
	poolCmd.AddCommand(poolCreateCmd)
	poolCmd.AddCommand(poolListCmd)
	poolCmd.AddCommand(poolShowCmd)
	poolCmd.AddCommand(poolDeleteCmd)

	// Flags for create command
	poolCreateCmd.Flags().String("vpc", "", "VPC name (required)")
	poolCreateCmd.Flags().String("cidr", "", "CIDR notation (e.g., 10.0.0.0/16) (required)")
	poolCreateCmd.Flags().String("name", "", "Pool name (required)")

	// Flags for list command
	poolListCmd.Flags().String("vpc", "", "VPC name (required)")

	// Flags for show command
	poolShowCmd.Flags().String("vpc", "", "VPC name (required)")
	poolShowCmd.Flags().String("name", "", "Pool name (required)")

	// Flags for delete command
	poolDeleteCmd.Flags().String("vpc", "", "VPC name (required)")
	poolDeleteCmd.Flags().String("name", "", "Pool name (required)")
	poolDeleteCmd.Flags().BoolVar(&poolDeleteForce, "force", false, "Force delete pool with all subnets")
	poolDeleteCmd.Flags().BoolVar(&poolDeleteYes, "yes", false, "Confirm force delete (required with --force)")
}