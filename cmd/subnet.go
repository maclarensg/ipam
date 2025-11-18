package cmd

import (
	"fmt"
	"ipam/internal/ipam"
	"ipam/internal/models"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

var (
	subnetVPCName      string
	subnetPoolName     string
	subnetPrefixLength string
	subnetName         string
)

var subnetCmd = &cobra.Command{
	Use:   "subnet",
	Short: "Manage subnets",
	Long:  `Allocate, list, show, and delete subnets within VPCs`,
}

var subnetAllocateCmd = &cobra.Command{
	Use:   "allocate",
	Short: "Allocate a new subnet",
	Long:  `Allocate a new subnet from a specific pool using best-fit algorithm with proper CIDR alignment`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Validate flags
		if subnetVPCName == "" {
			return fmt.Errorf("--vpc flag is required")
		}
		if subnetPoolName == "" {
			return fmt.Errorf("--pool flag is required")
		}
		if subnetPrefixLength == "" {
			return fmt.Errorf("--prefix flag is required")
		}
		if subnetName == "" {
			return fmt.Errorf("--name flag is required")
		}

		// Parse prefix length
		prefix, err := parsePrefixLength(subnetPrefixLength)
		if err != nil {
			return err
		}

		// Get VPC
		vpc, err := database.GetVPCByName(subnetVPCName)
		if err != nil {
			return err
		}

		// Get Pool
		pool, err := database.GetPoolByName(subnetVPCName, subnetPoolName)
		if err != nil {
			return err
		}

		// Get existing subnets in this pool
		subnets, err := database.ListSubnetsByPool(subnetVPCName, subnetPoolName)
		if err != nil {
			return err
		}

		// Check if subnet name already exists in VPC
		allSubnets, err := database.ListSubnetsByVPC(subnetVPCName)
		if err != nil {
			return err
		}
		for _, subnet := range allSubnets {
			if subnet.Name == subnetName {
				return fmt.Errorf("subnet name '%s' already exists in VPC '%s'", subnetName, subnetVPCName)
			}
		}

		// Allocate subnet using best-fit algorithm
		allocator := ipam.NewAllocator()
		result, err := allocator.AllocateSubnetFromPool(pool, prefix, subnets)
		if err != nil {
			return err
		}

		if !result.Success {
			return fmt.Errorf("%s", result.Error)
		}

		// Calculate subnet size
		size, _ := ipam.CalculateSubnetSize(prefix)

		// Create subnet record
		subnet := &models.Subnet{
			VPCID:        vpc.ID,
			PoolID:       pool.ID,
			Name:         subnetName,
			CIDR:         result.CIDR,
			IPStart:      result.IPStart,
			IPEnd:        result.IPEnd,
			PrefixLength: prefix,
			Size:         size,
		}

		if err := database.CreateSubnet(subnet); err != nil {
			return err
		}

		fmt.Printf("✓ Allocated %s as '%s' from pool '%s'\n", result.CIDR, subnetName, subnetPoolName)
		return nil
	},
}

var subnetListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all subnets in a VPC",
	Long:  `List all allocated subnets in a specific VPC`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if subnetVPCName == "" {
			return fmt.Errorf("--vpc flag is required")
		}

		subnets, err := database.ListSubnetsByVPC(subnetVPCName)
		if err != nil {
			return err
		}

		if len(subnets) == 0 {
			fmt.Printf("No subnets found in VPC '%s'\n", subnetVPCName)
			return nil
		}

		// Print header
		fmt.Printf("%-20s %-15s %-18s %-10s %-20s\n",
			"NAME", "POOL", "CIDR", "SIZE", "CREATED")
		fmt.Println(strings.Repeat("-", 85))

		// Get pool information for display
		pools := make(map[int64]string)
		allPools, err := database.ListPoolsByVPC(subnetVPCName)
		if err != nil {
			return err
		}
		for _, pool := range allPools {
			pools[pool.ID] = pool.Name
		}

		// Print subnets
		for _, subnet := range subnets {
			poolName := pools[subnet.PoolID]
			if poolName == "" {
				poolName = "unknown"
			}
			fmt.Printf("%-20s %-15s %-18s %-10s %-20s\n",
				subnet.Name,
				poolName,
				subnet.CIDR,
				formatNumber(subnet.Size),
				subnet.CreatedAt.Format("2006-01-02 15:04:05"),
			)
		}

		return nil
	},
}

var subnetShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show subnet details",
	Long:  `Show detailed information about a specific subnet`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if subnetVPCName == "" {
			return fmt.Errorf("--vpc flag is required")
		}
		if subnetName == "" {
			return fmt.Errorf("--name flag is required")
		}

		subnet, err := database.GetSubnetByName(subnetVPCName, subnetName)
		if err != nil {
			return err
		}

		fmt.Printf("Subnet: %s\n", subnet.Name)
		fmt.Println(strings.Repeat("=", 60))
		fmt.Printf("CIDR:           %s\n", subnet.CIDR)
		fmt.Printf("Size:           %s IPs\n", formatNumber(subnet.Size))
		fmt.Printf("IP Range:       %s - %s\n", ipam.IntToIP(subnet.IPStart), ipam.IntToIP(subnet.IPEnd))
		fmt.Printf("Prefix Length:  /%d\n", subnet.PrefixLength)
		fmt.Printf("Created:        %s\n", subnet.CreatedAt.Format("2006-01-02 15:04:05"))

		return nil
	},
}

var subnetDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a subnet",
	Long:  `Delete/deallocate a subnet from a VPC`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if subnetVPCName == "" {
			return fmt.Errorf("--vpc flag is required")
		}
		if subnetName == "" {
			return fmt.Errorf("--name flag is required")
		}

		// Get subnet to retrieve size before deletion
		subnet, err := database.GetSubnetByName(subnetVPCName, subnetName)
		if err != nil {
			return err
		}

		if err := database.DeleteSubnet(subnetVPCName, subnetName); err != nil {
			return err
		}

		fmt.Printf("✓ Subnet '%s' deleted (%s IPs freed)\n", subnetName, formatNumber(subnet.Size))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(subnetCmd)
	subnetCmd.AddCommand(subnetAllocateCmd)
	subnetCmd.AddCommand(subnetListCmd)
	subnetCmd.AddCommand(subnetShowCmd)
	subnetCmd.AddCommand(subnetDeleteCmd)

	// Flags for allocate command
	subnetAllocateCmd.Flags().StringVar(&subnetVPCName, "vpc", "", "VPC name (required)")
	subnetAllocateCmd.Flags().StringVar(&subnetPoolName, "pool", "", "Pool name (required)")
	subnetAllocateCmd.Flags().StringVar(&subnetPrefixLength, "prefix", "", "Prefix length (e.g., /27) (required)")
	subnetAllocateCmd.Flags().StringVar(&subnetName, "name", "", "Subnet name (required)")

	// Flags for list command
	subnetListCmd.Flags().StringVar(&subnetVPCName, "vpc", "", "VPC name (required)")

	// Flags for show command
	subnetShowCmd.Flags().StringVar(&subnetVPCName, "vpc", "", "VPC name (required)")
	subnetShowCmd.Flags().StringVar(&subnetName, "name", "", "Subnet name (required)")

	// Flags for delete command
	subnetDeleteCmd.Flags().StringVar(&subnetVPCName, "vpc", "", "VPC name (required)")
	subnetDeleteCmd.Flags().StringVar(&subnetName, "name", "", "Subnet name (required)")
}

// parsePrefixLength parses a prefix length string (e.g., "/27" or "27")
func parsePrefixLength(prefix string) (int, error) {
	// Remove leading slash if present
	prefix = strings.TrimPrefix(prefix, "/")

	// Parse as integer
	length, err := strconv.Atoi(prefix)
	if err != nil {
		return 0, fmt.Errorf("invalid prefix length: %s", prefix)
	}

	if length < 0 || length > 32 {
		return 0, fmt.Errorf("prefix length must be between 0 and 32, got %d", length)
	}

	return length, nil
}
