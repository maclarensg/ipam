package ipam

import (
	"fmt"
	"ipam/internal/models"
	"sort"
	"strings"
)

// Gap represents an available IP range
type Gap struct {
	Start uint32
	End   uint32
	Size  uint32
}

// AllocationResult represents the result of an allocation attempt
type AllocationResult struct {
	Success      bool
	CIDR         string
	IPStart      uint32
	IPEnd        uint32
	Error        string
	Suggestions  []string
}

// Allocator handles subnet allocation using best-fit algorithm
type Allocator struct {
}

// NewAllocator creates a new Allocator instance
func NewAllocator() *Allocator {
	return &Allocator{}
}

// FindAvailableGaps finds all available gaps in a VPC
func (a *Allocator) FindAvailableGaps(vpcStart, vpcEnd uint32, subnets []models.Subnet) []Gap {
	var gaps []Gap

	// Sort subnets by start IP
	sort.Slice(subnets, func(i, j int) bool {
		return subnets[i].IPStart < subnets[j].IPStart
	})

	// If no subnets, entire VPC is available
	if len(subnets) == 0 {
		return []Gap{{
			Start: vpcStart,
			End:   vpcEnd,
			Size:  vpcEnd - vpcStart + 1,
		}}
	}

	// Gap before first subnet
	if subnets[0].IPStart > vpcStart {
		gaps = append(gaps, Gap{
			Start: vpcStart,
			End:   subnets[0].IPStart - 1,
			Size:  subnets[0].IPStart - vpcStart,
		})
	}

	// Gaps between subnets
	for i := 0; i < len(subnets)-1; i++ {
		gapStart := subnets[i].IPEnd + 1
		gapEnd := subnets[i+1].IPStart - 1

		if gapStart <= gapEnd {
			gaps = append(gaps, Gap{
				Start: gapStart,
				End:   gapEnd,
				Size:  gapEnd - gapStart + 1,
			})
		}
	}

	// Gap after last subnet
	if subnets[len(subnets)-1].IPEnd < vpcEnd {
		gaps = append(gaps, Gap{
			Start: subnets[len(subnets)-1].IPEnd + 1,
			End:   vpcEnd,
			Size:  vpcEnd - subnets[len(subnets)-1].IPEnd,
		})
	}

	return gaps
}

// AllocateSubnet allocates a subnet using best-fit algorithm (DEPRECATED - use AllocateSubnetFromPool)
// This method is kept for backward compatibility but should not be used with the new pool-based architecture
func (a *Allocator) AllocateSubnet(vpc *models.VPC, prefixLength int, subnets []models.Subnet) (*AllocationResult, error) {
	return nil, fmt.Errorf("AllocateSubnet is deprecated - use AllocateSubnetFromPool with a specific pool instead")
}

// generateAllocationError generates an error message with suggestions (DEPRECATED)
func (a *Allocator) generateAllocationError(vpc *models.VPC, requestedPrefix int, requestedSize uint32, gaps []Gap, subnets []models.Subnet) (*AllocationResult, error) {
	return &AllocationResult{
		Success: false,
		Error:   "generateAllocationError is deprecated - use pool-based allocation",
	}, fmt.Errorf("generateAllocationError is deprecated - use pool-based allocation")
}

// CalculatePossibleAllocations calculates how many subnets of a given prefix can be allocated (DEPRECATED)
func (a *Allocator) CalculatePossibleAllocations(vpc *models.VPC, prefixLength int, subnets []models.Subnet) (int, error) {
	return 0, fmt.Errorf("CalculatePossibleAllocations is deprecated - use CalculatePossibleAllocationsInPool instead")
}

// AllocateSubnetFromPool allocates a subnet from a specific pool using best-fit algorithm
func (a *Allocator) AllocateSubnetFromPool(pool *models.Pool, prefixLength int, subnets []models.Subnet) (*AllocationResult, error) {
	// Validate prefix length
	if prefixLength < 0 || prefixLength > 32 {
		return nil, fmt.Errorf("prefix length must be between 0 and 32, got %d", prefixLength)
	}

	// Calculate required size and alignment
	requiredSize, err := CalculateSubnetSize(prefixLength)
	if err != nil {
		return nil, err
	}
	alignment := requiredSize

	// Find all available gaps in the pool
	gaps := a.FindAvailableGaps(pool.IPStart, pool.IPEnd, subnets)

	// Find candidates (gaps that can fit the requested subnet)
	type Candidate struct {
		Gap          Gap
		AlignedStart uint32
	}
	var candidates []Candidate

	for _, gap := range gaps {
		// Find the first aligned address within this gap
		alignedStart := FindNextAligned(gap.Start, alignment)

		// Check if the aligned subnet fits within the gap
		if alignedStart+requiredSize-1 <= gap.End {
			candidates = append(candidates, Candidate{
				Gap:          gap,
				AlignedStart: alignedStart,
			})
		}
	}

	// If no candidates found, return error with suggestions
	if len(candidates) == 0 {
		return a.generatePoolAllocationError(pool, prefixLength, requiredSize, gaps, subnets)
	}

	// Select the smallest gap (best-fit strategy)
	bestCandidate := candidates[0]
	for _, candidate := range candidates {
		if candidate.Gap.Size < bestCandidate.Gap.Size {
			bestCandidate = candidate
		}
	}

	// Create the allocation result
	allocatedStart := bestCandidate.AlignedStart
	allocatedEnd := allocatedStart + requiredSize - 1
	allocatedCIDR := fmt.Sprintf("%s/%d", IntToIP(allocatedStart), prefixLength)

	return &AllocationResult{
		Success: true,
		CIDR:    allocatedCIDR,
		IPStart: allocatedStart,
		IPEnd:   allocatedEnd,
	}, nil
}

// generatePoolAllocationError generates an error message with suggestions for pool allocation
func (a *Allocator) generatePoolAllocationError(pool *models.Pool, requestedPrefix int, requestedSize uint32, gaps []Gap, subnets []models.Subnet) (*AllocationResult, error) {
	// Find the largest gap
	var largestGap uint32 = 0
	for _, gap := range gaps {
		if gap.Size > largestGap {
			largestGap = gap.Size
		}
	}

	// Generate suggestions for what CAN be allocated
	var suggestions []string

	// Check each prefix size from /32 up to /0
	for prefix := 32; prefix >= 0; prefix-- {
		size, _ := CalculateSubnetSize(prefix)
		alignment := size

		// Count how many allocations of this size are possible
		possibleCount := 0
		for _, gap := range gaps {
			// Try to fit as many aligned subnets as possible in this gap
			currentPos := gap.Start
			for currentPos <= gap.End {
				alignedStart := FindNextAligned(currentPos, alignment)
				if alignedStart+size-1 <= gap.End {
					possibleCount++
					currentPos = alignedStart + size
				} else {
					break
				}
			}
		}

		if possibleCount > 0 {
			suggestions = append(suggestions, fmt.Sprintf("  ✓ /%d (%d IPs) - %d possible allocations", prefix, size, possibleCount))
		} else {
			// Stop at the first prefix that can't be allocated
			suggestions = append(suggestions, fmt.Sprintf("  ✗ /%d (%d IPs) - NOT ENOUGH SPACE", prefix, size))
			break
		}
	}

	// Build error message
	var errMsg strings.Builder
	errMsg.WriteString(fmt.Sprintf("Cannot allocate /%d in pool '%s'\n\n", requestedPrefix, pool.Name))
	errMsg.WriteString(fmt.Sprintf("Reason: Largest available contiguous block is %d IPs\n", largestGap))
	errMsg.WriteString(fmt.Sprintf("        A /%d requires %d IPs\n\n", requestedPrefix, requestedSize))

	if len(suggestions) > 0 {
		errMsg.WriteString("Suggestions (What CAN be allocated):\n")
		// Reverse suggestions to show from largest to smallest
		for i := len(suggestions) - 1; i >= 0; i-- {
			errMsg.WriteString(suggestions[i] + "\n")
		}
	}

	return &AllocationResult{
		Success:     false,
		Error:       errMsg.String(),
		Suggestions: suggestions,
	}, fmt.Errorf("%s", errMsg.String())
}

// CalculatePossibleAllocationsInPool calculates how many subnets of a given prefix can be allocated in a pool
func (a *Allocator) CalculatePossibleAllocationsInPool(pool *models.Pool, prefixLength int, subnets []models.Subnet) (int, error) {
	size, err := CalculateSubnetSize(prefixLength)
	if err != nil {
		return 0, err
	}
	alignment := size

	gaps := a.FindAvailableGaps(pool.IPStart, pool.IPEnd, subnets)

	count := 0
	for _, gap := range gaps {
		currentPos := gap.Start
		for currentPos <= gap.End {
			alignedStart := FindNextAligned(currentPos, alignment)
			if alignedStart+size-1 <= gap.End {
				count++
				currentPos = alignedStart + size
			} else {
				break
			}
		}
	}

	return count, nil
}
