package cmd

import (
	"fmt"
	"ipam/internal/ipam"
	"ipam/internal/report"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var (
	reportVPCName    string
	detailed         bool
	availablePrefix  string
	poolName         string
	outputHTML       string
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

// reportAllCmd generates reports for all VPCs
var reportAllCmd = &cobra.Command{
	Use:   "all",
	Short: "Generate report for all VPCs",
	Long:  `Generate a comprehensive report showing all VPCs, pools, and subnets. Use -o flag to output HTML report.`,
	RunE:  runReportAll,
}

func runReportAll(cmd *cobra.Command, args []string) error {
	// Get all VPCs
	vpcs, err := database.ListVPCs()
	if err != nil {
		return fmt.Errorf("failed to list VPCs: %w", err)
	}

	// Prepare report data
	var allVPCsData report.AllVPCsReportData
	allVPCsData.Summary.GeneratedAt = getCurrentTime()

	for _, vpc := range vpcs {
		// Get VPC stats
		vpcStats, err := database.GetVPCWithStats(vpc.Name)
		if err != nil {
			continue
		}

		// Get pools for this VPC
		pools, err := database.ListPoolsByVPC(vpc.Name)
		if err != nil {
			continue
		}

		vpcData := report.VPCReportData{
			VPC:   *vpcStats,
			Pools: make([]report.PoolReportData, 0),
		}

		for _, pool := range pools {
			poolStats, err := database.GetPoolWithStats(vpc.Name, pool.Name)
			if err != nil {
				continue
			}

			subnets, err := database.ListSubnetsByPool(vpc.Name, pool.Name)
			if err != nil {
				continue
			}

			poolData := report.PoolReportData{
				Pool:    *poolStats,
				Subnets: subnets,
			}
			vpcData.Pools = append(vpcData.Pools, poolData)

			// Update summary
			allVPCsData.Summary.TotalSubnets += len(subnets)
		}

		allVPCsData.VPCs = append(allVPCsData.VPCs, vpcData)

		// Update summary
		allVPCsData.Summary.TotalPools += vpcStats.PoolCount
		allVPCsData.Summary.TotalIPs += vpcStats.TotalIPs
		allVPCsData.Summary.UsedIPs += vpcStats.UsedIPs
	}

	allVPCsData.Summary.TotalVPCs = len(vpcs)
	allVPCsData.Summary.AvailableIPs = allVPCsData.Summary.TotalIPs - allVPCsData.Summary.UsedIPs
	if allVPCsData.Summary.TotalIPs > 0 {
		allVPCsData.Summary.OverallUtil = (float64(allVPCsData.Summary.UsedIPs) / float64(allVPCsData.Summary.TotalIPs)) * 100
	}

	// Generate HTML report if output flag is specified
	if outputHTML != "" {
		if err := report.GenerateHTMLReport(allVPCsData, outputHTML); err != nil {
			return fmt.Errorf("failed to generate HTML report: %w", err)
		}
		fmt.Printf("✓ HTML report generated: %s\n", outputHTML)
		return nil
	}

	// Otherwise, print text report to console
	printTextReportAll(allVPCsData)
	return nil
}

func printTextReportAll(data report.AllVPCsReportData) {
	fmt.Println("╔════════════════════════════════════════════════════════════════╗")
	fmt.Println("║                    IPAM - All VPCs Report                      ║")
	fmt.Println("╚════════════════════════════════════════════════════════════════╝")
	fmt.Println()

	// Summary
	fmt.Println("SUMMARY")
	fmt.Println(strings.Repeat("=", 70))
	fmt.Printf("Total VPCs:        %d\n", data.Summary.TotalVPCs)
	fmt.Printf("Total Pools:       %d\n", data.Summary.TotalPools)
	fmt.Printf("Total Subnets:     %d\n", data.Summary.TotalSubnets)
	fmt.Printf("Total IPs:         %s\n", formatNumber(data.Summary.TotalIPs))
	fmt.Printf("Used IPs:          %s (%.2f%%)\n", formatNumber(data.Summary.UsedIPs), data.Summary.OverallUtil)
	fmt.Printf("Available IPs:     %s\n", formatNumber(data.Summary.AvailableIPs))
	fmt.Printf("Generated:         %s\n", data.Summary.GeneratedAt.Format("2006-01-02 15:04:05"))
	fmt.Println()

	// VPCs
	if len(data.VPCs) == 0 {
		fmt.Println("No VPCs found. Create a VPC to get started!")
		return
	}

	for _, vpcData := range data.VPCs {
		fmt.Printf("\n📍 VPC: %s\n", vpcData.VPC.Name)
		fmt.Println(strings.Repeat("━", 70))
		fmt.Printf("Pools: %d | Total IPs: %s | Used: %s (%.2f%%) | Available: %s\n",
			vpcData.VPC.PoolCount,
			formatNumber(vpcData.VPC.TotalIPs),
			formatNumber(vpcData.VPC.UsedIPs),
			vpcData.VPC.Utilization,
			formatNumber(vpcData.VPC.AvailableIPs))
		fmt.Println()

		if len(vpcData.Pools) == 0 {
			fmt.Println("  No pools configured")
			continue
		}

		for _, poolData := range vpcData.Pools {
			fmt.Printf("  📦 Pool: %s (%s)\n", poolData.Pool.Name, poolData.Pool.CIDR)
			fmt.Printf("     Total: %s | Used: %s (%.2f%%) | Available: %s\n",
				formatNumber(poolData.Pool.TotalIPs),
				formatNumber(poolData.Pool.UsedIPs),
				poolData.Pool.Utilization,
				formatNumber(poolData.Pool.AvailableIPs))

			if len(poolData.Subnets) > 0 {
				fmt.Println("     Subnets:")
				for _, subnet := range poolData.Subnets {
					fmt.Printf("       • %s (%s) - %s\n",
						subnet.Name,
						subnet.CIDR,
						formatNumber(subnet.Size)+" IPs")
				}
			} else {
				fmt.Println("     No subnets allocated")
			}
			fmt.Println()
		}
	}

	fmt.Println()
	fmt.Println("Tip: Use 'ipam report all -o report.html' to generate a beautiful HTML report!")
}

func getCurrentTime() time.Time {
	return time.Now()
}

func init() {
	rootCmd.AddCommand(reportCmd)
	reportCmd.AddCommand(reportAllCmd)

	reportCmd.Flags().StringVar(&reportVPCName, "vpc", "", "VPC name (required)")
	reportCmd.Flags().StringVar(&poolName, "pool", "", "Pool name (optional - for pool-specific reports)")
	reportCmd.Flags().BoolVar(&detailed, "detailed", false, "Show detailed report with all gaps")
	reportCmd.Flags().StringVar(&availablePrefix, "available", "", "Check if a specific prefix can be allocated")

	reportAllCmd.Flags().StringVarP(&outputHTML, "output", "o", "", "Output HTML report to file")
}
