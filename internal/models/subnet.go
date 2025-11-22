package models

import (
	"time"
)

// Subnet represents an allocated subnet within a specific pool
type Subnet struct {
	ID           int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	VPCID        int64     `json:"vpc_id" gorm:"not null;index;uniqueIndex:idx_vpc_subnet_name"`
	PoolID       int64     `json:"pool_id" gorm:"not null;index"`
	Name         string    `json:"name" gorm:"not null;uniqueIndex:idx_vpc_subnet_name"`
	CIDR         string    `json:"cidr" gorm:"not null"`
	IPStart      uint32    `json:"ip_start" gorm:"not null;index:idx_subnets_ip_range"`
	IPEnd        uint32    `json:"ip_end" gorm:"not null;index:idx_subnets_ip_range"`
	PrefixLength int       `json:"prefix_length" gorm:"not null"`
	Size         uint32    `json:"size" gorm:"not null"`
	CreatedAt    time.Time `json:"created_at" gorm:"autoCreateTime"`
	VPC          VPC       `json:"-" gorm:"foreignKey:VPCID;constraint:OnDelete:CASCADE"`
	Pool         Pool      `json:"-" gorm:"foreignKey:PoolID;constraint:OnDelete:CASCADE"`
}

// String returns a string representation of the subnet
func (s *Subnet) String() string {
	return s.CIDR
}
