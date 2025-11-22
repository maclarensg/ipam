package db

import (
	"fmt"
	"ipam/internal/config"
	"ipam/internal/models"
	"testing"
)

// Helper function to create in-memory SQLite database for testing
func setupTestDB(t *testing.T) *GormDatabase {
	cfg := &config.Config{
		Database: config.DatabaseConfig{
			Type: config.SQLite,
			URL:  ":memory:", // In-memory SQLite database
		},
	}

	db, err := NewGorm(cfg)
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	return db
}

// Test VPC Operations
func TestCreateVPC(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	vpc := &models.VPC{Name: "test-vpc"}
	err := db.CreateVPC(vpc)
	if err != nil {
		t.Fatalf("Failed to create VPC: %v", err)
	}

	if vpc.ID == 0 {
		t.Error("VPC ID should be set after creation")
	}
}

func TestGetVPCByName(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Create VPC
	vpc := &models.VPC{Name: "test-vpc"}
	db.CreateVPC(vpc)

	// Get VPC
	retrieved, err := db.GetVPCByName("test-vpc")
	if err != nil {
		t.Fatalf("Failed to get VPC: %v", err)
	}

	if retrieved.Name != "test-vpc" {
		t.Errorf("Expected name 'test-vpc', got '%s'", retrieved.Name)
	}
}

func TestGetVPCByName_NotFound(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	_, err := db.GetVPCByName("nonexistent")
	if err == nil {
		t.Error("Expected error for non-existent VPC")
	}
}

func TestListVPCs(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Create multiple VPCs
	db.CreateVPC(&models.VPC{Name: "vpc1"})
	db.CreateVPC(&models.VPC{Name: "vpc2"})
	db.CreateVPC(&models.VPC{Name: "vpc3"})

	vpcs, err := db.ListVPCs()
	if err != nil {
		t.Fatalf("Failed to list VPCs: %v", err)
	}

	if len(vpcs) != 3 {
		t.Errorf("Expected 3 VPCs, got %d", len(vpcs))
	}
}

func TestDeleteVPC(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Create VPC
	vpc := &models.VPC{Name: "test-vpc"}
	db.CreateVPC(vpc)

	// Delete VPC
	err := db.DeleteVPC("test-vpc")
	if err != nil {
		t.Fatalf("Failed to delete VPC: %v", err)
	}

	// Verify deletion
	_, err = db.GetVPCByName("test-vpc")
	if err == nil {
		t.Error("VPC should not exist after deletion")
	}
}

func TestDeleteVPC_WithPools(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Create VPC and Pool
	vpc := &models.VPC{Name: "test-vpc"}
	db.CreateVPC(vpc)

	pool := &models.Pool{
		VPCID:    vpc.ID,
		Name:     "test-pool",
		CIDR:     "10.0.0.0/16",
		IPStart:  167772160,
		IPEnd:    167837695,
		TotalIPs: 65536,
	}
	db.CreatePool(pool)

	// Try to delete VPC (should fail)
	err := db.DeleteVPC("test-vpc")
	if err == nil {
		t.Error("Should not be able to delete VPC with pools")
	}
}

// Test Pool Operations
func TestCreatePool(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Create VPC first
	vpc := &models.VPC{Name: "test-vpc"}
	db.CreateVPC(vpc)

	// Create Pool
	pool := &models.Pool{
		VPCID:    vpc.ID,
		Name:     "test-pool",
		CIDR:     "10.0.0.0/16",
		IPStart:  167772160,
		IPEnd:    167837695,
		TotalIPs: 65536,
	}

	err := db.CreatePool(pool)
	if err != nil {
		t.Fatalf("Failed to create pool: %v", err)
	}

	if pool.ID == 0 {
		t.Error("Pool ID should be set after creation")
	}
}

func TestGetPoolByName(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Create VPC and Pool
	vpc := &models.VPC{Name: "test-vpc"}
	db.CreateVPC(vpc)

	pool := &models.Pool{
		VPCID:    vpc.ID,
		Name:     "test-pool",
		CIDR:     "10.0.0.0/16",
		IPStart:  167772160,
		IPEnd:    167837695,
		TotalIPs: 65536,
	}
	db.CreatePool(pool)

	// Get Pool
	retrieved, err := db.GetPoolByName("test-vpc", "test-pool")
	if err != nil {
		t.Fatalf("Failed to get pool: %v", err)
	}

	if retrieved.Name != "test-pool" {
		t.Errorf("Expected name 'test-pool', got '%s'", retrieved.Name)
	}
}

func TestListPoolsByVPC(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Create VPC
	vpc := &models.VPC{Name: "test-vpc"}
	db.CreateVPC(vpc)

	// Create multiple pools
	for i := 1; i <= 3; i++ {
		pool := &models.Pool{
			VPCID:    vpc.ID,
			Name:     fmt.Sprintf("pool-%d", i),
			CIDR:     fmt.Sprintf("10.%d.0.0/16", i),
			IPStart:  uint32(167772160 + (i * 65536)),
			IPEnd:    uint32(167837695 + (i * 65536)),
			TotalIPs: 65536,
		}
		db.CreatePool(pool)
	}

	pools, err := db.ListPoolsByVPC("test-vpc")
	if err != nil {
		t.Fatalf("Failed to list pools: %v", err)
	}

	if len(pools) != 3 {
		t.Errorf("Expected 3 pools, got %d", len(pools))
	}
}

func TestDeletePool_WithSubnets(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Create VPC, Pool, and Subnet
	vpc := &models.VPC{Name: "test-vpc"}
	db.CreateVPC(vpc)

	pool := &models.Pool{
		VPCID:    vpc.ID,
		Name:     "test-pool",
		CIDR:     "10.0.0.0/16",
		IPStart:  167772160,
		IPEnd:    167837695,
		TotalIPs: 65536,
	}
	db.CreatePool(pool)

	subnet := &models.Subnet{
		VPCID:        vpc.ID,
		PoolID:       pool.ID,
		Name:         "test-subnet",
		CIDR:         "10.0.0.0/24",
		IPStart:      167772160,
		IPEnd:        167772415,
		PrefixLength: 24,
		Size:         256,
	}
	db.CreateSubnet(subnet)

	// Try to delete pool (should fail)
	err := db.DeletePool("test-vpc", "test-pool")
	if err == nil {
		t.Error("Should not be able to delete pool with subnets")
	}
}

// Test Subnet Operations
func TestCreateSubnet(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Create VPC and Pool
	vpc := &models.VPC{Name: "test-vpc"}
	db.CreateVPC(vpc)

	pool := &models.Pool{
		VPCID:    vpc.ID,
		Name:     "test-pool",
		CIDR:     "10.0.0.0/16",
		IPStart:  167772160,
		IPEnd:    167837695,
		TotalIPs: 65536,
	}
	db.CreatePool(pool)

	// Create Subnet
	subnet := &models.Subnet{
		VPCID:        vpc.ID,
		PoolID:       pool.ID,
		Name:         "test-subnet",
		CIDR:         "10.0.0.0/24",
		IPStart:      167772160,
		IPEnd:        167772415,
		PrefixLength: 24,
		Size:         256,
	}

	err := db.CreateSubnet(subnet)
	if err != nil {
		t.Fatalf("Failed to create subnet: %v", err)
	}

	if subnet.ID == 0 {
		t.Error("Subnet ID should be set after creation")
	}
}

func TestGetSubnetByName(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Create VPC, Pool, and Subnet
	vpc := &models.VPC{Name: "test-vpc"}
	db.CreateVPC(vpc)

	pool := &models.Pool{
		VPCID:    vpc.ID,
		Name:     "test-pool",
		CIDR:     "10.0.0.0/16",
		IPStart:  167772160,
		IPEnd:    167837695,
		TotalIPs: 65536,
	}
	db.CreatePool(pool)

	subnet := &models.Subnet{
		VPCID:        vpc.ID,
		PoolID:       pool.ID,
		Name:         "test-subnet",
		CIDR:         "10.0.0.0/24",
		IPStart:      167772160,
		IPEnd:        167772415,
		PrefixLength: 24,
		Size:         256,
	}
	db.CreateSubnet(subnet)

	// Get Subnet
	retrieved, err := db.GetSubnetByName("test-vpc", "test-subnet")
	if err != nil {
		t.Fatalf("Failed to get subnet: %v", err)
	}

	if retrieved.Name != "test-subnet" {
		t.Errorf("Expected name 'test-subnet', got '%s'", retrieved.Name)
	}
}

func TestListSubnetsByVPC(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Create VPC and Pool
	vpc := &models.VPC{Name: "test-vpc"}
	db.CreateVPC(vpc)

	pool := &models.Pool{
		VPCID:    vpc.ID,
		Name:     "test-pool",
		CIDR:     "10.0.0.0/16",
		IPStart:  167772160,
		IPEnd:    167837695,
		TotalIPs: 65536,
	}
	db.CreatePool(pool)

	// Create multiple subnets
	for i := 0; i < 3; i++ {
		subnet := &models.Subnet{
			VPCID:        vpc.ID,
			PoolID:       pool.ID,
			Name:         fmt.Sprintf("subnet-%d", i),
			CIDR:         fmt.Sprintf("10.0.%d.0/24", i),
			IPStart:      uint32(167772160 + (i * 256)),
			IPEnd:        uint32(167772415 + (i * 256)),
			PrefixLength: 24,
			Size:         256,
		}
		db.CreateSubnet(subnet)
	}

	subnets, err := db.ListSubnetsByVPC("test-vpc")
	if err != nil {
		t.Fatalf("Failed to list subnets: %v", err)
	}

	if len(subnets) != 3 {
		t.Errorf("Expected 3 subnets, got %d", len(subnets))
	}
}

func TestDeleteSubnet(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Create VPC, Pool, and Subnet
	vpc := &models.VPC{Name: "test-vpc"}
	db.CreateVPC(vpc)

	pool := &models.Pool{
		VPCID:    vpc.ID,
		Name:     "test-pool",
		CIDR:     "10.0.0.0/16",
		IPStart:  167772160,
		IPEnd:    167837695,
		TotalIPs: 65536,
	}
	db.CreatePool(pool)

	subnet := &models.Subnet{
		VPCID:        vpc.ID,
		PoolID:       pool.ID,
		Name:         "test-subnet",
		CIDR:         "10.0.0.0/24",
		IPStart:      167772160,
		IPEnd:        167772415,
		PrefixLength: 24,
		Size:         256,
	}
	db.CreateSubnet(subnet)

	// Delete subnet
	err := db.DeleteSubnet("test-vpc", "test-subnet")
	if err != nil {
		t.Fatalf("Failed to delete subnet: %v", err)
	}

	// Verify deletion
	_, err = db.GetSubnetByName("test-vpc", "test-subnet")
	if err == nil {
		t.Error("Subnet should not exist after deletion")
	}
}

// Test Statistics
func TestGetVPCWithStats(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Create VPC and Pool
	vpc := &models.VPC{Name: "test-vpc"}
	db.CreateVPC(vpc)

	pool := &models.Pool{
		VPCID:    vpc.ID,
		Name:     "test-pool",
		CIDR:     "10.0.0.0/16",
		IPStart:  167772160,
		IPEnd:    167837695,
		TotalIPs: 65536,
	}
	db.CreatePool(pool)

	subnet := &models.Subnet{
		VPCID:        vpc.ID,
		PoolID:       pool.ID,
		Name:         "test-subnet",
		CIDR:         "10.0.0.0/24",
		IPStart:      167772160,
		IPEnd:        167772415,
		PrefixLength: 24,
		Size:         256,
	}
	db.CreateSubnet(subnet)

	// Get stats
	stats, err := db.GetVPCWithStats("test-vpc")
	if err != nil {
		t.Fatalf("Failed to get VPC stats: %v", err)
	}

	if stats.TotalIPs != 65536 {
		t.Errorf("Expected total IPs 65536, got %d", stats.TotalIPs)
	}

	if stats.UsedIPs != 256 {
		t.Errorf("Expected used IPs 256, got %d", stats.UsedIPs)
	}

	if stats.PoolCount != 1 {
		t.Errorf("Expected pool count 1, got %d", stats.PoolCount)
	}
}

func TestGetPoolWithStats(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Create VPC and Pool
	vpc := &models.VPC{Name: "test-vpc"}
	db.CreateVPC(vpc)

	pool := &models.Pool{
		VPCID:    vpc.ID,
		Name:     "test-pool",
		CIDR:     "10.0.0.0/16",
		IPStart:  167772160,
		IPEnd:    167837695,
		TotalIPs: 65536,
	}
	db.CreatePool(pool)

	subnet := &models.Subnet{
		VPCID:        vpc.ID,
		PoolID:       pool.ID,
		Name:         "test-subnet",
		CIDR:         "10.0.0.0/24",
		IPStart:      167772160,
		IPEnd:        167772415,
		PrefixLength: 24,
		Size:         256,
	}
	db.CreateSubnet(subnet)

	// Get stats
	stats, err := db.GetPoolWithStats("test-vpc", "test-pool")
	if err != nil {
		t.Fatalf("Failed to get pool stats: %v", err)
	}

	if stats.TotalIPs != 65536 {
		t.Errorf("Expected total IPs 65536, got %d", stats.TotalIPs)
	}

	if stats.UsedIPs != 256 {
		t.Errorf("Expected used IPs 256, got %d", stats.UsedIPs)
	}

	if stats.AvailableIPs != 65280 {
		t.Errorf("Expected available IPs 65280, got %d", stats.AvailableIPs)
	}
}

// Test ListSubnetsByPool
func TestListSubnetsByPool(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Create VPC and Pool
	vpc := &models.VPC{Name: "test-vpc"}
	db.CreateVPC(vpc)

	pool := &models.Pool{
		VPCID:    vpc.ID,
		Name:     "test-pool",
		CIDR:     "10.0.0.0/16",
		IPStart:  167772160,
		IPEnd:    167837695,
		TotalIPs: 65536,
	}
	db.CreatePool(pool)

	// Create multiple subnets in this pool
	for i := 0; i < 3; i++ {
		subnet := &models.Subnet{
			VPCID:        vpc.ID,
			PoolID:       pool.ID,
			Name:         fmt.Sprintf("subnet-%d", i),
			CIDR:         fmt.Sprintf("10.0.%d.0/24", i),
			IPStart:      uint32(167772160 + (i * 256)),
			IPEnd:        uint32(167772415 + (i * 256)),
			PrefixLength: 24,
			Size:         256,
		}
		db.CreateSubnet(subnet)
	}

	// List subnets by pool
	subnets, err := db.ListSubnetsByPool("test-vpc", "test-pool")
	if err != nil {
		t.Fatalf("Failed to list subnets by pool: %v", err)
	}

	if len(subnets) != 3 {
		t.Errorf("Expected 3 subnets, got %d", len(subnets))
	}

	// Verify subnets are ordered by IP start
	for i := 0; i < len(subnets)-1; i++ {
		if subnets[i].IPStart > subnets[i+1].IPStart {
			t.Error("Subnets should be ordered by IP start")
		}
	}
}

// Test DeletePool_NotFound
func TestDeletePool_NotFound(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Create VPC
	vpc := &models.VPC{Name: "test-vpc"}
	db.CreateVPC(vpc)

	// Try to delete non-existent pool
	err := db.DeletePool("test-vpc", "nonexistent-pool")
	if err == nil {
		t.Error("Expected error for non-existent pool")
	}
}

// Test GetPoolByName_NotFound
func TestGetPoolByName_NotFound(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Create VPC
	vpc := &models.VPC{Name: "test-vpc"}
	db.CreateVPC(vpc)

	// Try to get non-existent pool
	_, err := db.GetPoolByName("test-vpc", "nonexistent-pool")
	if err == nil {
		t.Error("Expected error for non-existent pool")
	}
}
