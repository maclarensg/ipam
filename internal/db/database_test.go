package db

import (
	"ipam/internal/models"
	"os"
	"path/filepath"
	"testing"
)

func setupTestDB(t *testing.T) (*Database, func()) {
	// Create temporary directory for test database
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	db, err := New(dbPath)
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	cleanup := func() {
		db.Close()
		os.RemoveAll(tmpDir)
	}

	return db, cleanup
}

func TestCreateVPC(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	vpc := &models.VPC{
		Name: "test-vpc",
	}

	err := db.CreateVPC(vpc)
	if err != nil {
		t.Fatalf("CreateVPC() error = %v", err)
	}

	if vpc.ID == 0 {
		t.Error("CreateVPC() did not set VPC ID")
	}
}

func TestCreateVPC_DuplicateName(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	vpc1 := &models.VPC{
		Name: "duplicate",
	}

	vpc2 := &models.VPC{
		Name: "duplicate",
	}

	if err := db.CreateVPC(vpc1); err != nil {
		t.Fatalf("First CreateVPC() failed: %v", err)
	}

	err := db.CreateVPC(vpc2)
	if err == nil {
		t.Error("CreateVPC() should fail with duplicate name")
	}
}

func TestGetVPCByName(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	original := &models.VPC{
		Name: "test-vpc",
	}

	if err := db.CreateVPC(original); err != nil {
		t.Fatalf("CreateVPC() failed: %v", err)
	}

	retrieved, err := db.GetVPCByName("test-vpc")
	if err != nil {
		t.Fatalf("GetVPCByName() error = %v", err)
	}

	if retrieved.Name != original.Name {
		t.Errorf("GetVPCByName() Name = %s, want %s", retrieved.Name, original.Name)
	}
}

func TestGetVPCByName_NotFound(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	_, err := db.GetVPCByName("nonexistent")
	if err == nil {
		t.Error("GetVPCByName() should return error for non-existent VPC")
	}
}

func TestListVPCs(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Create multiple VPCs
	vpcs := []*models.VPC{
		{Name: "vpc1"},
		{Name: "vpc2"},
		{Name: "vpc3"},
	}

	for _, vpc := range vpcs {
		if err := db.CreateVPC(vpc); err != nil {
			t.Fatalf("CreateVPC() failed: %v", err)
		}
	}

	list, err := db.ListVPCs()
	if err != nil {
		t.Fatalf("ListVPCs() error = %v", err)
	}

	if len(list) != 3 {
		t.Errorf("ListVPCs() returned %d VPCs, want 3", len(list))
	}
}

func TestDeleteVPC(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	vpc := &models.VPC{
		Name: "delete-me",
	}

	if err := db.CreateVPC(vpc); err != nil {
		t.Fatalf("CreateVPC() failed: %v", err)
	}

	err := db.DeleteVPC("delete-me")
	if err != nil {
		t.Fatalf("DeleteVPC() error = %v", err)
	}

	_, err = db.GetVPCByName("delete-me")
	if err == nil {
		t.Error("VPC should not exist after deletion")
	}
}

func TestDeleteVPC_WithSubnets(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	vpc := &models.VPC{
		Name: "vpc-with-pools",
	}

	if err := db.CreateVPC(vpc); err != nil {
		t.Fatalf("CreateVPC() failed: %v", err)
	}

	pool := &models.Pool{
		VPCID:    vpc.ID,
		Name:     "test-pool",
		CIDR:     "10.0.0.0/16",
		IPStart:  167772160,
		IPEnd:    167837695,
		TotalIPs: 65536,
	}

	if err := db.CreatePool(pool); err != nil {
		t.Fatalf("CreatePool() failed: %v", err)
	}

	err := db.DeleteVPC("vpc-with-pools")
	if err == nil {
		t.Error("DeleteVPC() should fail when pools exist")
	}
}

func TestCreatePool(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	vpc := &models.VPC{
		Name: "test-vpc",
	}

	if err := db.CreateVPC(vpc); err != nil {
		t.Fatalf("CreateVPC() failed: %v", err)
	}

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
		t.Fatalf("CreatePool() error = %v", err)
	}

	if pool.ID == 0 {
		t.Error("CreatePool() did not set Pool ID")
	}
}

func TestCreateSubnet(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	vpc := &models.VPC{
		Name: "test-vpc",
	}

	if err := db.CreateVPC(vpc); err != nil {
		t.Fatalf("CreateVPC() failed: %v", err)
	}

	pool := &models.Pool{
		VPCID:    vpc.ID,
		Name:     "test-pool",
		CIDR:     "10.0.0.0/16",
		IPStart:  167772160,
		IPEnd:    167837695,
		TotalIPs: 65536,
	}

	if err := db.CreatePool(pool); err != nil {
		t.Fatalf("CreatePool() failed: %v", err)
	}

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
		t.Fatalf("CreateSubnet() error = %v", err)
	}

	if subnet.ID == 0 {
		t.Error("CreateSubnet() did not set Subnet ID")
	}
}

func TestGetVPCWithStats(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	vpc := &models.VPC{
		Name: "test-vpc",
	}

	if err := db.CreateVPC(vpc); err != nil {
		t.Fatalf("CreateVPC() failed: %v", err)
	}

	// Create pool
	pool := &models.Pool{
		VPCID:    vpc.ID,
		Name:     "test-pool",
		CIDR:     "10.0.0.0/16",
		IPStart:  167772160,
		IPEnd:    167837695,
		TotalIPs: 65536,
	}

	if err := db.CreatePool(pool); err != nil {
		t.Fatalf("CreatePool() failed: %v", err)
	}

	// Add subnet to pool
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

	if err := db.CreateSubnet(subnet); err != nil {
		t.Fatalf("CreateSubnet() failed: %v", err)
	}

	stats, err := db.GetVPCWithStats("test-vpc")
	if err != nil {
		t.Fatalf("GetVPCWithStats() error = %v", err)
	}

	if stats.UsedIPs != 256 {
		t.Errorf("GetVPCWithStats() UsedIPs = %d, want 256", stats.UsedIPs)
	}

	if stats.AvailableIPs != 65280 {
		t.Errorf("GetVPCWithStats() AvailableIPs = %d, want 65280", stats.AvailableIPs)
	}

	expectedUtilization := (256.0 / 65536.0) * 100
	if stats.Utilization < expectedUtilization-0.01 || stats.Utilization > expectedUtilization+0.01 {
		t.Errorf("GetVPCWithStats() Utilization = %.2f%%, want %.2f%%", stats.Utilization, expectedUtilization)
	}
}

func TestDeleteSubnet(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	vpc := &models.VPC{
		Name: "test-vpc",
	}

	if err := db.CreateVPC(vpc); err != nil {
		t.Fatalf("CreateVPC() failed: %v", err)
	}

	pool := &models.Pool{
		VPCID:    vpc.ID,
		Name:     "test-pool",
		CIDR:     "10.0.0.0/16",
		IPStart:  167772160,
		IPEnd:    167837695,
		TotalIPs: 65536,
	}

	if err := db.CreatePool(pool); err != nil {
		t.Fatalf("CreatePool() failed: %v", err)
	}

	subnet := &models.Subnet{
		VPCID:        vpc.ID,
		PoolID:       pool.ID,
		Name:         "delete-me",
		CIDR:         "10.0.0.0/24",
		IPStart:      167772160,
		IPEnd:        167772415,
		PrefixLength: 24,
		Size:         256,
	}

	if err := db.CreateSubnet(subnet); err != nil {
		t.Fatalf("CreateSubnet() failed: %v", err)
	}

	err := db.DeleteSubnet("test-vpc", "delete-me")
	if err != nil {
		t.Fatalf("DeleteSubnet() error = %v", err)
	}

	_, err = db.GetSubnetByName("test-vpc", "delete-me")
	if err == nil {
		t.Error("Subnet should not exist after deletion")
	}
}

func TestListPoolsByVPC(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	vpc := &models.VPC{
		Name: "test-vpc",
	}

	if err := db.CreateVPC(vpc); err != nil {
		t.Fatalf("CreateVPC() failed: %v", err)
	}

	pools := []*models.Pool{
		{VPCID: vpc.ID, Name: "pool1", CIDR: "10.0.0.0/16", IPStart: 167772160, IPEnd: 167837695, TotalIPs: 65536},
		{VPCID: vpc.ID, Name: "pool2", CIDR: "172.16.0.0/16", IPStart: 2886729728, IPEnd: 2886795263, TotalIPs: 65536},
	}

	for _, pool := range pools {
		if err := db.CreatePool(pool); err != nil {
			t.Fatalf("CreatePool() failed: %v", err)
		}
	}

	list, err := db.ListPoolsByVPC("test-vpc")
	if err != nil {
		t.Fatalf("ListPoolsByVPC() error = %v", err)
	}

	if len(list) != 2 {
		t.Errorf("ListPoolsByVPC() returned %d pools, want 2", len(list))
	}
}

func TestListSubnetsByVPC(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	vpc := &models.VPC{
		Name: "test-vpc",
	}

	if err := db.CreateVPC(vpc); err != nil {
		t.Fatalf("CreateVPC() failed: %v", err)
	}

	pool := &models.Pool{
		VPCID:    vpc.ID,
		Name:     "test-pool",
		CIDR:     "10.0.0.0/16",
		IPStart:  167772160,
		IPEnd:    167837695,
		TotalIPs: 65536,
	}

	if err := db.CreatePool(pool); err != nil {
		t.Fatalf("CreatePool() failed: %v", err)
	}

	subnets := []*models.Subnet{
		{VPCID: vpc.ID, PoolID: pool.ID, Name: "subnet1", CIDR: "10.0.0.0/24", IPStart: 167772160, IPEnd: 167772415, PrefixLength: 24, Size: 256},
		{VPCID: vpc.ID, PoolID: pool.ID, Name: "subnet2", CIDR: "10.0.1.0/24", IPStart: 167772416, IPEnd: 167772671, PrefixLength: 24, Size: 256},
	}

	for _, subnet := range subnets {
		if err := db.CreateSubnet(subnet); err != nil {
			t.Fatalf("CreateSubnet() failed: %v", err)
		}
	}

	list, err := db.ListSubnetsByVPC("test-vpc")
	if err != nil {
		t.Fatalf("ListSubnetsByVPC() error = %v", err)
	}

	if len(list) != 2 {
		t.Errorf("ListSubnetsByVPC() returned %d subnets, want 2", len(list))
	}

	// Verify order by ip_start
	if list[0].IPStart > list[1].IPStart {
		t.Error("ListSubnetsByVPC() should return subnets ordered by ip_start")
	}
}

// Benchmark tests
func BenchmarkCreateVPC(b *testing.B) {
	tmpDir := b.TempDir()
	dbPath := filepath.Join(tmpDir, "bench.db")
	db, _ := New(dbPath)
	defer db.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		vpc := &models.VPC{
			Name: "bench-vpc",
		}
		db.CreateVPC(vpc)
	}
}

func BenchmarkListVPCs(b *testing.B) {
	tmpDir := b.TempDir()
	dbPath := filepath.Join(tmpDir, "bench.db")
	db, _ := New(dbPath)
	defer db.Close()

	// Create some VPCs
	for i := 0; i < 10; i++ {
		vpc := &models.VPC{
			Name: "vpc",
		}
		db.CreateVPC(vpc)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		db.ListVPCs()
	}
}
