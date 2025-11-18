package models

import (
	"time"
)

// Pool represents an IP pool within a VPC with a specific CIDR block
type Pool struct {
	ID        int64     `json:"id"`
	VPCID     int64     `json:"vpc_id"`
	Name      string    `json:"name"`
	CIDR      string    `json:"cidr"`
	IPStart   uint32    `json:"ip_start"`
	IPEnd     uint32    `json:"ip_end"`
	TotalIPs  uint32    `json:"total_ips"`
	CreatedAt time.Time `json:"created_at"`
}

// PoolWithStats extends Pool with utilization statistics
type PoolWithStats struct {
	Pool
	UsedIPs      uint32  `json:"used_ips"`
	AvailableIPs uint32  `json:"available_ips"`
	Utilization  float64 `json:"utilization"`
}

// CalculateUtilization returns the percentage of IPs used in the pool
func (p *PoolWithStats) CalculateUtilization() float64 {
	if p.TotalIPs == 0 {
		return 0
	}
	return (float64(p.UsedIPs) / float64(p.TotalIPs)) * 100
}

// String returns a string representation of the pool
func (p *Pool) String() string {
	return p.CIDR
}