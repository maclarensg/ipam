package ipam

import (
	"ipam/internal/models"
	"testing"
)

func TestValidateSubnetInVPC(t *testing.T) {
	vpcStart, _ := IPToInt("10.0.0.0")
	vpcEnd, _ := IPToInt("10.0.255.255")

	tests := []struct {
		name        string
		subnetStart string
		subnetEnd   string
		wantErr     bool
	}{
		{
			"Valid - subnet within VPC",
			"10.0.1.0",
			"10.0.1.255",
			false,
		},
		{
			"Valid - subnet at VPC start",
			"10.0.0.0",
			"10.0.0.255",
			false,
		},
		{
			"Valid - subnet at VPC end",
			"10.0.255.0",
			"10.0.255.255",
			false,
		},
		{
			"Invalid - subnet starts before VPC",
			"9.255.255.0",
			"10.0.0.255",
			true,
		},
		{
			"Invalid - subnet ends after VPC",
			"10.0.255.0",
			"10.1.0.0",
			true,
		},
		{
			"Invalid - subnet completely outside VPC",
			"192.168.0.0",
			"192.168.0.255",
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			subnetStart, _ := IPToInt(tt.subnetStart)
			subnetEnd, _ := IPToInt(tt.subnetEnd)

			err := ValidateSubnetInVPC(subnetStart, subnetEnd, vpcStart, vpcEnd)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateSubnetInVPC() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCheckOverlap(t *testing.T) {
	tests := []struct {
		name   string
		start1 string
		end1   string
		start2 string
		end2   string
		want   bool
	}{
		{
			"No overlap - range1 before range2",
			"10.0.0.0", "10.0.0.31",
			"10.0.0.32", "10.0.0.63",
			false,
		},
		{
			"No overlap - range2 before range1",
			"10.0.0.32", "10.0.0.63",
			"10.0.0.0", "10.0.0.31",
			false,
		},
		{
			"Overlap - range1 starts in range2",
			"10.0.0.16", "10.0.0.47",
			"10.0.0.0", "10.0.0.31",
			true,
		},
		{
			"Overlap - range2 starts in range1",
			"10.0.0.0", "10.0.0.31",
			"10.0.0.16", "10.0.0.47",
			true,
		},
		{
			"Overlap - range1 contains range2",
			"10.0.0.0", "10.0.0.63",
			"10.0.0.16", "10.0.0.31",
			true,
		},
		{
			"Overlap - range2 contains range1",
			"10.0.0.16", "10.0.0.31",
			"10.0.0.0", "10.0.0.63",
			true,
		},
		{
			"Overlap - exact match",
			"10.0.0.0", "10.0.0.31",
			"10.0.0.0", "10.0.0.31",
			true,
		},
		{
			"Adjacent - touching boundaries",
			"10.0.0.0", "10.0.0.31",
			"10.0.0.32", "10.0.0.63",
			false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start1, _ := IPToInt(tt.start1)
			end1, _ := IPToInt(tt.end1)
			start2, _ := IPToInt(tt.start2)
			end2, _ := IPToInt(tt.end2)

			got := CheckOverlap(start1, end1, start2, end2)
			if got != tt.want {
				t.Errorf("CheckOverlap() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidateNoOverlap(t *testing.T) {
	// Create some existing subnets
	subnet1Start, _ := IPToInt("10.0.0.0")
	subnet1End, _ := IPToInt("10.0.0.31")
	subnet2Start, _ := IPToInt("10.0.1.0")
	subnet2End, _ := IPToInt("10.0.1.255")

	existingSubnets := []models.Subnet{
		{
			Name:    "subnet1",
			CIDR:    "10.0.0.0/27",
			IPStart: subnet1Start,
			IPEnd:   subnet1End,
		},
		{
			Name:    "subnet2",
			CIDR:    "10.0.1.0/24",
			IPStart: subnet2Start,
			IPEnd:   subnet2End,
		},
	}

	tests := []struct {
		name     string
		newStart string
		newEnd   string
		wantErr  bool
	}{
		{
			"Valid - no overlap",
			"10.0.2.0",
			"10.0.2.255",
			false,
		},
		{
			"Valid - between existing subnets",
			"10.0.0.64",
			"10.0.0.127",
			false,
		},
		{
			"Invalid - overlaps with subnet1",
			"10.0.0.16",
			"10.0.0.47",
			true,
		},
		{
			"Invalid - overlaps with subnet2",
			"10.0.0.128",
			"10.0.1.127",
			true,
		},
		{
			"Invalid - exact match with subnet1",
			"10.0.0.0",
			"10.0.0.31",
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newStart, _ := IPToInt(tt.newStart)
			newEnd, _ := IPToInt(tt.newEnd)

			err := ValidateNoOverlap(newStart, newEnd, existingSubnets)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateNoOverlap() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateSubnetAllocation(t *testing.T) {
	vpcStart, _ := IPToInt("10.0.0.0")
	vpcEnd, _ := IPToInt("10.0.255.255")

	subnet1Start, _ := IPToInt("10.0.0.0")
	subnet1End, _ := IPToInt("10.0.0.31")

	existingSubnets := []models.Subnet{
		{
			Name:    "existing",
			CIDR:    "10.0.0.0/27",
			IPStart: subnet1Start,
			IPEnd:   subnet1End,
		},
	}

	tests := []struct {
		name     string
		newStart string
		newEnd   string
		wantErr  bool
	}{
		{
			"Valid - fits in VPC and no overlap",
			"10.0.1.0",
			"10.0.1.255",
			false,
		},
		{
			"Invalid - overlaps existing subnet",
			"10.0.0.16",
			"10.0.0.47",
			true,
		},
		{
			"Invalid - outside VPC range",
			"10.1.0.0",
			"10.1.0.255",
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newStart, _ := IPToInt(tt.newStart)
			newEnd, _ := IPToInt(tt.newEnd)

			err := ValidateSubnetAllocation(newStart, newEnd, vpcStart, vpcEnd, existingSubnets)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateSubnetAllocation() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// Benchmark tests
func BenchmarkCheckOverlap(b *testing.B) {
	start1, _ := IPToInt("10.0.0.0")
	end1, _ := IPToInt("10.0.0.31")
	start2, _ := IPToInt("10.0.0.16")
	end2, _ := IPToInt("10.0.0.47")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		CheckOverlap(start1, end1, start2, end2)
	}
}
