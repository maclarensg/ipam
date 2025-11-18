package cmd

import (
	"fmt"
	"ipam/internal/ipam"
	"strings"

	"github.com/spf13/cobra"
)

var (
	reportVPCName    string
	detailed         bool
	availablePrefix  string
	poolName         string
)

var reportCmd = &cobra.Command{
	Use:   "report",
	Short: "Generate VPC or pool reports",
	Long:  `Generate utilization and availability reports for VPCs or specific pools`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if reportVPCName == "" {
			return fmt.Errorf("--vpc flag is required")
		}

		if poolName != "" {
			// Generate pool-specific report
			return generatePoolReport(reportVPCName, poolName)
		}

		// Generate VPC-wide report
		return generateVPCReport(reportVPCName)
	},
}

func generateVPCReport(vpcName string) error {
	// Get VPC with stats
	stats, err := database.GetVPCWithStats(vpcName)
	if err != nil {
		return err
	}

	// Get pools
	pools, err := database.ListPoolsByVPC(vpcName)
	if err != nil {
		return err
	}

	// Get subnets
	subnets, err := database.ListSubnetsByVPC(vpcName)
	if err != nil {
		return err
	}

	// Print basic report
	fmt.Printf("VPC: %s\n", stats.Name)
	fmt.Println(strings.Repeat("=", 68))
	fmt.Printf("Pools:          %d\n", stats.PoolCount)
	fmt.Printf("Total IPs:      %s\n", formatNumber(stats.TotalIPs))
	fmt.Printf("Allocated IPs:  %s (%.2f%%)\n", formatNumber(stats.UsedIPs), stats.Utilization)
	fmt.Printf("Available IPs:  %s (%.2f%%)\n", formatNumber(stats.AvailableIPs), 100-stats.Utilization)
	fmt.Println()

	// Show pools summary
	if len(pools) > 0 {
		fmt.Printf("Pools (%d):\n", len(pools))
		fmt.Printf("  %-15s %-18s %-12s %-12s %-10s\n", "NAME", "CIDR", "TOTAL IPs", "USED IPs", "UTIL%")
		fmt.Printf("  %s\n", strings.Repeat("-", 75))
		for _, pool := range pools {
			poolStats, err := database.GetPoolWithStats(vpcName, pool.Name)
			if err != nil {
				continue
			}
			fmt.Printf("  %-15s %-18s %-12s %-12s %.2f%%\n",
				pool.Name, pool.CIDR, formatNumber(pool.TotalIPs),
				formatNumber(poolStats.UsedIPs), poolStats.Utilization)
		}
		fmt.Println()
	}

	// Show allocated subnets
	if len(subnets) > 0 {
		fmt.Printf("Allocated Subnets (%d):\n", len(subnets))

		// Get pool names for display
		poolNames := make(map[int64]string)
		for _, pool := range pools {
			poolNames[pool.ID] = pool.Name
		}

		fmt.Printf("  %-18s %-15s %-20s %s\n", "CIDR", "POOL", "NAME", "IPs")
		fmt.Printf("  %s\n", strings.Repeat("-", 65))
		for _, subnet := range subnets {
			poolName := poolNames[subnet.PoolID]
			if poolName == "" {
				poolName = "unknown"
			}
			fmt.Printf("  %-18s %-15s %-20s %s\n",
				subnet.CIDR, poolName, subnet.Name, formatNumber(subnet.Size))
		}
		fmt.Println()
	} else {
		fmt.Println("No allocated subnets")
		fmt.Println()
	}

	return nil
}

func generatePoolReport(vpcName, poolName string) error {
	// Get pool with stats
	poolStats, err := database.GetPoolWithStats(vpcName, poolName)
	if err != nil {
		return err
	}

	// Get subnets in this pool
	subnets, err := database.ListSubnetsByPool(vpcName, poolName)
	if err != nil {
		return err
	}

	// Print basic report
	fmt.Printf("Pool: %s (%s) in VPC: %s\n", poolStats.Name, poolStats.CIDR, vpcName)
	fmt.Println(strings.Repeat("=", 68))
	fmt.Printf("Total IPs:      %s\n", formatNumber(poolStats.TotalIPs))
	fmt.Printf("Allocated IPs:  %s (%.2f%%)\n", formatNumber(poolStats.UsedIPs), poolStats.Utilization)
	fmt.Printf("Available IPs:  %s (%.2f%%)\n", formatNumber(poolStats.AvailableIPs), 100-poolStats.Utilization)
	fmt.Printf("IP Range:       %s - %s\n", ipam.IntToIP(poolStats.IPStart), ipam.IntToIP(poolStats.IPEnd))
	fmt.Println()

	// Show allocated subnets
	if len(subnets) > 0 {
		fmt.Printf("Allocated Subnets (%d):\n", len(subnets))
		fmt.Printf("  %-18s %-20s %s\n", "CIDR", "NAME", "IPs")
		fmt.Printf("  %s\n", strings.Repeat("-", 50))
		for _, subnet := range subnets {
			fmt.Printf("  %-18s %-20s %s\n",
				subnet.CIDR, subnet.Name, formatNumber(subnet.Size))
		}
		fmt.Println()
	} else {
		fmt.Println("No allocated subnets")
		fmt.Println()
	}

	// Show available gaps if detailed or available prefix is specified
	if detailed || availablePrefix != "" {
		allocator := ipam.NewAllocator()
		gaps := allocator.FindAvailableGaps(poolStats.IPStart, poolStats.IPEnd, subnets)

		if len(gaps) > 0 {
			fmt.Printf("Available Gaps (%d):\n", len(gaps))

			// Find largest gap
			var largestGap ipam.Gap
			for _, gap := range gaps {
				if gap.Size > largestGap.Size {
					largestGap = gap
				}
			}

			for _, gap := range gaps {
				suffix := ""
				if gap.Start == largestGap.Start && gap.End == largestGap.End {
					suffix = " (largest)"
				}
				fmt.Printf("  %s - %s   %s IPs%s\n",
					ipam.IntToIP(gap.Start),
					ipam.IntToIP(gap.End),
					formatNumber(gap.Size),
					suffix)
			}
			fmt.Println()

			// Show fragmentation level
			fragmentation := "Low"
			if len(gaps) > 5 {
				fragmentation = "High"
			} else if len(gaps) > 2 {
				fragmentation = "Medium"
			}
			fmt.Printf("Fragmentation: %s (%d gaps)\n", fragmentation, len(gaps))
		} else {
			fmt.Println("No available gaps (Pool is fully allocated)")
		}
		fmt.Println()
	}

	// Check if a specific prefix can be allocated
	if availablePrefix != "" {
		prefix, err := parsePrefixLength(availablePrefix)
		if err != nil {
			return err
		}

		allocator := ipam.NewAllocator()
		count, err := allocator.CalculatePossibleAllocationsInPool(&poolStats.Pool, prefix, subnets)
		if err != nil {
			return err
		}

		size, _ := ipam.CalculateSubnetSize(prefix)
		if count > 0 {
			fmt.Printf("✓ Can allocate /%d (%s IPs): %d possible allocation(s)\n",
				prefix, formatNumber(size), count)
		} else {
			fmt.Printf("✗ Cannot allocate /%d (%s IPs): insufficient space\n",
				prefix, formatNumber(size))

			// Show what CAN be allocated
			fmt.Println("\nSuggestions (What CAN be allocated):")
			for p := 32; p >= 0; p-- {
				c, _ := allocator.CalculatePossibleAllocationsInPool(&poolStats.Pool, p, subnets)
				if c > 0 {
					s, _ := ipam.CalculateSubnetSize(p)
					fmt.Printf("  ✓ /%d (%s IPs) - %d possible allocation(s)\n",
						p, formatNumber(s), c)
				} else {
					s, _ := ipam.CalculateSubnetSize(p)
					fmt.Printf("  ✗ /%d (%s IPs) - NOT ENOUGH SPACE\n", p, formatNumber(s))
					break
				}
			}
		}
	}

	return nil
}

func init() {
	rootCmd.AddCommand(reportCmd)
	reportCmd.Flags().StringVar(&reportVPCName, "vpc", "", "VPC name (required)")
	reportCmd.Flags().StringVar(&poolName, "pool", "", "Pool name (optional - for pool-specific reports)")
	reportCmd.Flags().BoolVar(&detailed, "detailed", false, "Show detailed report with all gaps")
	reportCmd.Flags().StringVar(&availablePrefix, "available", "", "Check if a specific prefix can be allocated")
}
