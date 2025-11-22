package models

import (
	"time"
)

// Pool represents an IP pool within a VPC with a specific CIDR block
type Pool struct {
	ID        int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	VPCID     int64     `json:"vpc_id" gorm:"not null;index;uniqueIndex:idx_vpc_pool_name"`
	Name      string    `json:"name" gorm:"not null;uniqueIndex:idx_vpc_pool_name"`
	CIDR      string    `json:"cidr" gorm:"not null"`
	IPStart   uint32    `json:"ip_start" gorm:"not null"`
	IPEnd     uint32    `json:"ip_end" gorm:"not null"`
	TotalIPs  uint32    `json:"total_ips" gorm:"not null"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	VPC       VPC       `json:"-" gorm:"foreignKey:VPCID;constraint:OnDelete:CASCADE"`
	Subnets   []Subnet  `json:"-" gorm:"foreignKey:PoolID;constraint:OnDelete:CASCADE"`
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