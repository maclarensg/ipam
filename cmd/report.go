package cmd

import (
	"fmt"
	"ipam/internal/ipam"
	"strings"

	"github.com/spf13/cobra"
)

var (
	detailed         bool
	availablePrefix  string
)

var reportCmd = &cobra.Command{
	Use:   "report",
	Short: "Generate VPC reports",
	Long:  `Generate utilization and availability reports for VPCs`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if vpcName == "" {
			return fmt.Errorf("--vpc flag is required")
		}

		// Get VPC with stats
		stats, err := database.GetVPCWithStats(vpcName)
		if err != nil {
			return err
		}

		// Get subnets
		subnets, err := database.ListSubnetsByVPC(vpcName)
		if err != nil {
			return err
		}

		// Print basic report
		fmt.Printf("VPC: %s (%s)\n", stats.Name, stats.CIDR)
		fmt.Println(strings.Repeat("=", 68))
		fmt.Printf("Total IPs:      %s\n", formatNumber(stats.TotalIPs))
		fmt.Printf("Allocated IPs:  %s (%.2f%%)\n", formatNumber(stats.UsedIPs), stats.Utilization)
		fmt.Printf("Available IPs:  %s (%.2f%%)\n", formatNumber(stats.AvailableIPs), 100-stats.Utilization)
		fmt.Println()

		// Show allocated subnets
		if len(subnets) > 0 {
			fmt.Printf("Allocated Subnets (%d):\n", len(subnets))
			for _, subnet := range subnets {
				fmt.Printf("  %-18s %-20s %s IPs\n",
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
			gaps := allocator.FindAvailableGaps(stats.IPStart, stats.IPEnd, subnets)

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
				fmt.Println("No available gaps (VPC is fully allocated)")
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
			count, err := allocator.CalculatePossibleAllocations(&stats.VPC, prefix, subnets)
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
					c, _ := allocator.CalculatePossibleAllocations(&stats.VPC, p, subnets)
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
	},
}

func init() {
	rootCmd.AddCommand(reportCmd)
	reportCmd.Flags().StringVar(&vpcName, "vpc", "", "VPC name (required)")
	reportCmd.Flags().BoolVar(&detailed, "detailed", false, "Show detailed report with all gaps")
	reportCmd.Flags().StringVar(&availablePrefix, "available", "", "Check if a specific prefix can be allocated")
}
