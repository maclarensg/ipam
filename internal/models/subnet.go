package models

import (
	"time"
)

// Subnet represents an allocated subnet within a specific pool
type Subnet struct {
	ID           int64     `json:"id"`
	VPCID        int64     `json:"vpc_id"`
	PoolID       int64     `json:"pool_id"`
	Name         string    `json:"name"`
	CIDR         string    `json:"cidr"`
	IPStart      uint32    `json:"ip_start"`
	IPEnd        uint32    `json:"ip_end"`
	PrefixLength int       `json:"prefix_length"`
	Size         uint32    `json:"size"`
	CreatedAt    time.Time `json:"created_at"`
}

// String returns a string representation of the subnet
func (s *Subnet) String() string {
	return s.CIDR
}
