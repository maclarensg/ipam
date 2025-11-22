package models

import (
	"time"
)

// VPC represents a Virtual Private Cloud that contains IP pools
type VPC struct {
	ID        int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Name      string    `json:"name" gorm:"uniqueIndex;not null"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	Pools     []Pool    `json:"-" gorm:"foreignKey:VPCID;constraint:OnDelete:CASCADE"`
}

// VPCWithStats extends VPC with aggregated utilization statistics from all pools
type VPCWithStats struct {
	VPC
	TotalIPs     uint32  `json:"total_ips"`      // Sum of all pools
	UsedIPs      uint32  `json:"used_ips"`       // Sum of all allocated IPs
	AvailableIPs uint32  `json:"available_ips"`  // Total - Used
	Utilization  float64 `json:"utilization"`    // Percentage used
	PoolCount    int     `json:"pool_count"`     // Number of pools
}

// CalculateUtilization returns the percentage of IPs used across all pools
func (v *VPCWithStats) CalculateUtilization() float64 {
	if v.TotalIPs == 0 {
		return 0
	}
	return (float64(v.UsedIPs) / float64(v.TotalIPs)) * 100
}
