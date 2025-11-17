package ipam

import (
	"fmt"
	"ipam/internal/models"
)

// ValidateSubnetInVPC checks if a subnet fits within VPC bounds
func ValidateSubnetInVPC(subnetStart, subnetEnd, vpcStart, vpcEnd uint32) error {
	if subnetStart < vpcStart {
		return fmt.Errorf("subnet starts outside VPC range (%s < %s)",
			IntToIP(subnetStart), IntToIP(vpcStart))
	}
	if subnetEnd > vpcEnd {
		return fmt.Errorf("subnet ends outside VPC range (%s > %s)",
			IntToIP(subnetEnd), IntToIP(vpcEnd))
	}
	return nil
}

// CheckOverlap checks if two IP ranges overlap
func CheckOverlap(start1, end1, start2, end2 uint32) bool {
	// Two ranges overlap if:
	// - start1 is between start2 and end2, OR
	// - end1 is between start2 and end2, OR
	// - start2 is between start1 and end1, OR
	// - end2 is between start1 and end1
	return (start1 <= end2 && end1 >= start2)
}

// ValidateNoOverlap checks if a new subnet overlaps with existing subnets
func ValidateNoOverlap(newStart, newEnd uint32, existingSubnets []models.Subnet) error {
	for _, subnet := range existingSubnets {
		if CheckOverlap(newStart, newEnd, subnet.IPStart, subnet.IPEnd) {
			return fmt.Errorf("subnet would overlap with existing subnet '%s' (%s)",
				subnet.Name, subnet.CIDR)
		}
	}
	return nil
}

// ValidateSubnetAllocation performs all validation checks for a new subnet allocation
func ValidateSubnetAllocation(start, end, vpcStart, vpcEnd uint32, existingSubnets []models.Subnet) error {
	// Check if subnet fits within VPC
	if err := ValidateSubnetInVPC(start, end, vpcStart, vpcEnd); err != nil {
		return err
	}

	// Check for overlaps with existing subnets
	if err := ValidateNoOverlap(start, end, existingSubnets); err != nil {
		return err
	}

	return nil
}
