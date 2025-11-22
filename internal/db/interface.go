package db

import "ipam/internal/models"

// Database defines the interface for database operations
type Database interface {
	Close() error

	// VPC Operations
	CreateVPC(vpc *models.VPC) error
	GetVPCByName(name string) (*models.VPC, error)
	ListVPCs() ([]models.VPC, error)
	DeleteVPC(name string) error
	GetVPCWithStats(name string) (*models.VPCWithStats, error)

	// Pool Operations
	CreatePool(pool *models.Pool) error
	GetPoolByName(vpcName, poolName string) (*models.Pool, error)
	ListPoolsByVPC(vpcName string) ([]models.Pool, error)
	DeletePool(vpcName, poolName string) error
	GetPoolWithStats(vpcName, poolName string) (*models.PoolWithStats, error)

	// Subnet Operations
	CreateSubnet(subnet *models.Subnet) error
	GetSubnetByName(vpcName, subnetName string) (*models.Subnet, error)
	ListSubnetsByVPC(vpcName string) ([]models.Subnet, error)
	ListSubnetsByPool(vpcName, poolName string) ([]models.Subnet, error)
	DeleteSubnet(vpcName, subnetName string) error
}
