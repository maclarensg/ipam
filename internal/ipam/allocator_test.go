package ipam

import (
	"ipam/internal/models"
	"strings"
	"testing"
)

func TestFindAvailableGaps(t *testing.T) {
	allocator := NewAllocator()
	vpcStart, _ := IPToInt("10.0.0.0")
	vpcEnd, _ := IPToInt("10.0.255.255")

	tests := []struct {
		name          string
		subnets       []models.Subnet
		expectedGaps  int
		checkGap      int // which gap to verify (0-indexed)
		expectedStart string
		expectedEnd   string
	}{
		{
			name:          "No subnets - entire VPC available",
			subnets:       []models.Subnet{},
			expectedGaps:  1,
			checkGap:      0,
			expectedStart: "10.0.0.0",
			expectedEnd:   "10.0.255.255",
		},
		{
			name: "One subnet - gaps before and after",
			subnets: []models.Subnet{
				{
					Name:    "middle",
					CIDR:    "10.0.1.0/24",
					IPStart: mustIPToInt("10.0.1.0"),
					IPEnd:   mustIPToInt("10.0.1.255"),
				},
			},
			expectedGaps:  2,
			checkGap:      0,
			expectedStart: "10.0.0.0",
			expectedEnd:   "10.0.0.255",
		},
		{
			name: "Subnet at start - gap only after",
			subnets: []models.Subnet{
				{
					Name:    "start",
					CIDR:    "10.0.0.0/24",
					IPStart: mustIPToInt("10.0.0.0"),
					IPEnd:   mustIPToInt("10.0.0.255"),
				},
			},
			expectedGaps:  1,
			checkGap:      0,
			expectedStart: "10.0.1.0",
			expectedEnd:   "10.0.255.255",
		},
		{
			name: "Multiple subnets with gaps",
			subnets: []models.Subnet{
				{
					Name:    "first",
					CIDR:    "10.0.0.0/27",
					IPStart: mustIPToInt("10.0.0.0"),
					IPEnd:   mustIPToInt("10.0.0.31"),
				},
				{
					Name:    "second",
					CIDR:    "10.0.1.0/24",
					IPStart: mustIPToInt("10.0.1.0"),
					IPEnd:   mustIPToInt("10.0.1.255"),
				},
			},
			expectedGaps:  2,
			checkGap:      0,
			expectedStart: "10.0.0.32",
			expectedEnd:   "10.0.0.255",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gaps := allocator.FindAvailableGaps(vpcStart, vpcEnd, tt.subnets)

			if len(gaps) != tt.expectedGaps {
				t.Errorf("FindAvailableGaps() returned %d gaps, want %d", len(gaps), tt.expectedGaps)
				return
			}

			if tt.checkGap >= 0 && tt.checkGap < len(gaps) {
				gap := gaps[tt.checkGap]
				gotStart := IntToIP(gap.Start)
				gotEnd := IntToIP(gap.End)

				if gotStart != tt.expectedStart {
					t.Errorf("Gap[%d] start = %s, want %s", tt.checkGap, gotStart, tt.expectedStart)
				}
				if gotEnd != tt.expectedEnd {
					t.Errorf("Gap[%d] end = %s, want %s", tt.checkGap, gotEnd, tt.expectedEnd)
				}
			}
		})
	}
}

func TestAllocateSubnetFromPool(t *testing.T) {
	allocator := NewAllocator()

	tests := []struct {
		name         string
		poolCIDR     string
		existingCIDRs []string
		allocPrefix  int
		wantSuccess  bool
		wantCIDR     string
		description  string
	}{
		{
			name:          "Allocate /27 in empty pool",
			poolCIDR:      "10.0.0.0/16",
			existingCIDRs: []string{},
			allocPrefix:   27,
			wantSuccess:   true,
			wantCIDR:      "10.0.0.0/27",
			description:   "Should allocate at pool start",
		},
		{
			name:     "Best-fit - smallest gap",
			poolCIDR: "10.0.0.0/16",
			existingCIDRs: []string{
				"10.0.0.0/27",   // 32 IPs
				"10.0.1.0/24",   // 256 IPs
			},
			allocPrefix: 25,        // needs 128 IPs
			wantSuccess: true,
			wantCIDR:    "10.0.0.128/25", // Should use gap between subnets (aligned)
			description: "Should choose smaller gap with proper alignment",
		},
		{
			name:     "Allocation with proper alignment",
			poolCIDR: "10.0.0.0/16",
			existingCIDRs: []string{
				"10.0.0.0/25", // ends at 10.0.0.127
			},
			allocPrefix: 25,
			wantSuccess: true,
			wantCIDR:    "10.0.0.128/25", // Next /25 aligned address
			description: "Should align to /25 boundary",
		},
		{
			name:          "Allocation too large for pool",
			poolCIDR:      "10.0.0.0/16",
			existingCIDRs: []string{},
			allocPrefix:   15, // needs 131,072 IPs but pool only has 65,536
			wantSuccess:   false,
			wantCIDR:      "",
			description:   "Should fail - prefix too large",
		},
		{
			name:     "Fragmented pool - find best fit",
			poolCIDR: "10.0.0.0/16",
			existingCIDRs: []string{
				"10.0.0.0/24",   // 256 IPs
				"10.0.2.0/23",   // 512 IPs
				"10.0.8.0/21",   // 2048 IPs
			},
			allocPrefix: 24,        // needs 256 IPs
			wantSuccess: true,
			wantCIDR:    "10.0.1.0/24", // Gap between first and second subnet
			description: "Should use best-fit in fragmented space",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup Pool
			poolStart, poolEnd, _ := CalculateIPRange(tt.poolCIDR)
			pool := &models.Pool{
				Name:    "test-pool",
				CIDR:    tt.poolCIDR,
				IPStart: poolStart,
				IPEnd:   poolEnd,
			}

			// Setup existing subnets
			var subnets []models.Subnet
			for _, cidr := range tt.existingCIDRs {
				start, end, _ := CalculateIPRange(cidr)
				_, prefix, _ := ParseCIDR(cidr)
				size, _ := CalculateSubnetSize(prefix)
				subnets = append(subnets, models.Subnet{
					CIDR:         cidr,
					IPStart:      start,
					IPEnd:        end,
					PrefixLength: prefix,
					Size:         size,
				})
			}

			// Attempt allocation
			result, err := allocator.AllocateSubnetFromPool(pool, tt.allocPrefix, subnets)

			if tt.wantSuccess {
				if err != nil {
					t.Errorf("%s: AllocateSubnetFromPool() unexpected error = %v", tt.description, err)
					return
				}
				if !result.Success {
					t.Errorf("%s: AllocateSubnetFromPool() failed, wanted success", tt.description)
					return
				}
				if result.CIDR != tt.wantCIDR {
					t.Errorf("%s: AllocateSubnetFromPool() CIDR = %s, want %s", tt.description, result.CIDR, tt.wantCIDR)
				}

				// Verify alignment
				alignment, _ := CalculateSubnetSize(tt.allocPrefix)
				if !IsAligned(result.IPStart, alignment) {
					t.Errorf("%s: Allocated IP %s is not aligned to /%d boundary",
						tt.description, IntToIP(result.IPStart), tt.allocPrefix)
				}

				// Verify no overlap with existing subnets
				for _, subnet := range subnets {
					if CheckOverlap(result.IPStart, result.IPEnd, subnet.IPStart, subnet.IPEnd) {
						t.Errorf("%s: New allocation overlaps with existing subnet %s",
							tt.description, subnet.CIDR)
					}
				}
			} else {
				if err == nil {
					t.Errorf("%s: AllocateSubnetFromPool() expected error, got success", tt.description)
				}
			}
		})
	}
}

func TestCalculatePossibleAllocationsInPool(t *testing.T) {
	allocator := NewAllocator()

	tests := []struct {
		name          string
		poolCIDR      string
		existingCIDRs []string
		checkPrefix   int
		wantCount     int
		description   string
	}{
		{
			name:          "Empty pool - many /27 possible",
			poolCIDR:      "10.0.0.0/16",
			existingCIDRs: []string{},
			checkPrefix:   27,
			wantCount:     2048, // 65536 / 32
			description:   "Should fit 2048 /27 subnets",
		},
		{
			name:          "Empty pool - one /16 possible",
			poolCIDR:      "10.0.0.0/16",
			existingCIDRs: []string{},
			checkPrefix:   16,
			wantCount:     1,
			description:   "Should fit exactly one /16",
		},
		{
			name:     "Partially filled pool",
			poolCIDR: "10.0.0.0/16",
			existingCIDRs: []string{
				"10.0.0.0/24", // takes 256 IPs
			},
			checkPrefix: 24,
			wantCount:   255, // 65536 / 256 - 1
			description: "Should calculate remaining /24 slots",
		},
		{
			name:          "Prefix too large for pool",
			poolCIDR:      "10.0.0.0/16",
			existingCIDRs: []string{},
			checkPrefix:   15,
			wantCount:     0,
			description:   "Should return 0 for impossible allocation",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup Pool
			poolStart, poolEnd, _ := CalculateIPRange(tt.poolCIDR)
			pool := &models.Pool{
				Name:    "test-pool",
				CIDR:    tt.poolCIDR,
				IPStart: poolStart,
				IPEnd:   poolEnd,
			}

			// Setup existing subnets
			var subnets []models.Subnet
			for _, cidr := range tt.existingCIDRs {
				start, end, _ := CalculateIPRange(cidr)
				_, prefix, _ := ParseCIDR(cidr)
				size, _ := CalculateSubnetSize(prefix)
				subnets = append(subnets, models.Subnet{
					CIDR:         cidr,
					IPStart:      start,
					IPEnd:        end,
					PrefixLength: prefix,
					Size:         size,
				})
			}

			count, err := allocator.CalculatePossibleAllocationsInPool(pool, tt.checkPrefix, subnets)
			if err != nil {
				t.Errorf("%s: CalculatePossibleAllocationsInPool() error = %v", tt.description, err)
				return
			}

			if count != tt.wantCount {
				t.Errorf("%s: CalculatePossibleAllocationsInPool() = %d, want %d",
					tt.description, count, tt.wantCount)
			}
		})
	}
}

func TestBestFitSelectionInPool(t *testing.T) {
	allocator := NewAllocator()

	// Create Pool with specific gaps
	poolStart, poolEnd, _ := CalculateIPRange("10.0.0.0/16")
	pool := &models.Pool{
		Name:    "test-pool",
		CIDR:    "10.0.0.0/16",
		IPStart: poolStart,
		IPEnd:   poolEnd,
	}

	// Create subnets that leave specific gaps:
	// Gap 1: 10.0.0.64 - 10.0.0.255 (192 IPs)
	// Gap 2: 10.0.2.0 - 10.0.255.255 (65,024 IPs)
	subnets := []models.Subnet{
		{
			Name:         "subnet1",
			CIDR:         "10.0.0.0/26",
			IPStart:      mustIPToInt("10.0.0.0"),
			IPEnd:        mustIPToInt("10.0.0.63"),
			PrefixLength: 26,
			Size:         64,
		},
		{
			Name:         "subnet2",
			CIDR:         "10.0.1.0/24",
			IPStart:      mustIPToInt("10.0.1.0"),
			IPEnd:        mustIPToInt("10.0.1.255"),
			PrefixLength: 24,
			Size:         256,
		},
	}

	// Test that /25 (128 IPs) chooses the smaller gap (192 IPs) over the larger one
	result, err := allocator.AllocateSubnetFromPool(pool, 25, subnets)
	if err != nil {
		t.Fatalf("AllocateSubnetFromPool() error = %v", err)
	}

	if !result.Success {
		t.Fatal("AllocateSubnetFromPool() failed, expected success")
	}

	// The allocation should be in the first gap (smaller)
	// With alignment to 128, it should be 10.0.0.128/25
	expectedCIDR := "10.0.0.128/25"
	if result.CIDR != expectedCIDR {
		t.Errorf("Best-fit failed: got %s, want %s (should choose smaller gap)",
			result.CIDR, expectedCIDR)
	}
}

func TestAllocateSubnetDeprecated(t *testing.T) {
	allocator := NewAllocator()
	
	// Create a fake VPC (this method is deprecated)
	vpc := &models.VPC{
		Name: "test-vpc",
	}
	
	var subnets []models.Subnet
	
	// This should return an error directing users to use pool-based allocation
	_, err := allocator.AllocateSubnet(vpc, 24, subnets)
	if err == nil {
		t.Error("AllocateSubnet() should return error directing to use pool-based allocation")
	}
	
	// Check that error message mentions pools
	if !strings.Contains(err.Error(), "pool") {
		t.Errorf("Error message should mention pools, got: %v", err)
	}
}

// Helper function for tests
func mustIPToInt(ip string) uint32 {
	result, err := IPToInt(ip)
	if err != nil {
		panic(err)
	}
	return result
}

// Benchmark tests
func BenchmarkFindAvailableGaps(b *testing.B) {
	allocator := NewAllocator()
	vpcStart, _ := IPToInt("10.0.0.0")
	vpcEnd, _ := IPToInt("10.0.255.255")

	subnets := []models.Subnet{
		{IPStart: mustIPToInt("10.0.0.0"), IPEnd: mustIPToInt("10.0.0.31")},
		{IPStart: mustIPToInt("10.0.1.0"), IPEnd: mustIPToInt("10.0.1.255")},
		{IPStart: mustIPToInt("10.0.5.0"), IPEnd: mustIPToInt("10.0.5.255")},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		allocator.FindAvailableGaps(vpcStart, vpcEnd, subnets)
	}
}

func BenchmarkAllocateSubnetFromPool(b *testing.B) {
	allocator := NewAllocator()
	poolStart, poolEnd, _ := CalculateIPRange("10.0.0.0/16")
	pool := &models.Pool{
		Name:    "test-pool",
		CIDR:    "10.0.0.0/16",
		IPStart: poolStart,
		IPEnd:   poolEnd,
	}

	subnets := []models.Subnet{
		{IPStart: mustIPToInt("10.0.0.0"), IPEnd: mustIPToInt("10.0.0.31")},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		allocator.AllocateSubnetFromPool(pool, 24, subnets)
	}
}
