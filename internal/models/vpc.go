package models

import (
	"time"
)

// VPC represents a Virtual Private Cloud with an IP address range
type VPC struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CIDR      string    `json:"cidr"`
	IPStart   uint32    `json:"ip_start"`
	IPEnd     uint32    `json:"ip_end"`
	TotalIPs  uint32    `json:"total_ips"`
	CreatedAt time.Time `json:"created_at"`
}

// VPCWithStats extends VPC with utilization statistics
type VPCWithStats struct {
	VPC
	UsedIPs      uint32  `json:"used_ips"`
	AvailableIPs uint32  `json:"available_ips"`
	Utilization  float64 `json:"utilization"`
}

// CalculateUtilization returns the percentage of IPs used
func (v *VPCWithStats) CalculateUtilization() float64 {
	if v.TotalIPs == 0 {
		return 0
	}
	return (float64(v.UsedIPs) / float64(v.TotalIPs)) * 100
}
