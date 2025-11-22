package db

import (
	"fmt"
	"ipam/internal/config"
	"ipam/internal/models"
	"os"
	"path/filepath"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// GormDatabase handles all database operations using GORM
type GormDatabase struct {
	db *gorm.DB
}

// NewGorm creates a new GORM-based Database instance
func NewGorm(cfg *config.Config) (*GormDatabase, error) {
	var dialector gorm.Dialector

	switch cfg.Database.Type {
	case config.SQLite:
		// Create directory if it doesn't exist
		dir := filepath.Dir(cfg.Database.URL)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create database directory: %w", err)
		}
		dialector = sqlite.Open(cfg.Database.URL)
	case config.PostgreSQL:
		dialector = postgres.Open(cfg.Database.URL)
	default:
		return nil, fmt.Errorf("unsupported database type: %s", cfg.Database.Type)
	}

	// Configure GORM
	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	}

	// For SQLite, disable foreign key constraints during migration
	if cfg.Database.Type == config.SQLite {
		gormConfig.DisableForeignKeyConstraintWhenMigrating = true
	}

	// Open database connection
	db, err := gorm.Open(dialector, gormConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Enable foreign keys for SQLite after connection
	if cfg.Database.Type == config.SQLite {
		db.Exec("PRAGMA foreign_keys = ON")
	}

	database := &GormDatabase{db: db}

	// Auto-migrate schema
	if err := database.initSchema(); err != nil {
		return nil, err
	}

	return database, nil
}

// Close closes the database connection
func (d *GormDatabase) Close() error {
	sqlDB, err := d.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// initSchema creates/updates the database tables using GORM AutoMigrate
func (d *GormDatabase) initSchema() error {
	err := d.db.AutoMigrate(&models.VPC{}, &models.Pool{}, &models.Subnet{})
	if err != nil {
		return fmt.Errorf("failed to migrate schema: %w", err)
	}
	return nil
}

// VPC Operations

// CreateVPC creates a new VPC
func (d *GormDatabase) CreateVPC(vpc *models.VPC) error {
	result := d.db.Create(vpc)
	if result.Error != nil {
		return fmt.Errorf("failed to create VPC: %w", result.Error)
	}
	return nil
}

// GetVPCByName retrieves a VPC by name
func (d *GormDatabase) GetVPCByName(name string) (*models.VPC, error) {
	var vpc models.VPC
	result := d.db.Where("name = ?", name).First(&vpc)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("VPC '%s' not found", name)
		}
		return nil, fmt.Errorf("failed to get VPC: %w", result.Error)
	}
	return &vpc, nil
}

// ListVPCs retrieves all VPCs
func (d *GormDatabase) ListVPCs() ([]models.VPC, error) {
	var vpcs []models.VPC
	result := d.db.Order("name").Find(&vpcs)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to list VPCs: %w", result.Error)
	}
	return vpcs, nil
}

// DeleteVPC deletes a VPC (only if no pools exist)
func (d *GormDatabase) DeleteVPC(name string) error {
	// First, get the VPC
	vpc, err := d.GetVPCByName(name)
	if err != nil {
		return err
	}

	// Check if any pools exist
	var count int64
	d.db.Model(&models.Pool{}).Where("vpc_id = ?", vpc.ID).Count(&count)
	if count > 0 {
		return fmt.Errorf("cannot delete VPC '%s': %d pool(s) still exist", name, count)
	}

	// Delete the VPC
	result := d.db.Delete(vpc)
	if result.Error != nil {
		return fmt.Errorf("failed to delete VPC: %w", result.Error)
	}

	return nil
}

// GetVPCWithStats retrieves a VPC with aggregated utilization statistics from all pools
func (d *GormDatabase) GetVPCWithStats(name string) (*models.VPCWithStats, error) {
	vpc, err := d.GetVPCByName(name)
	if err != nil {
		return nil, err
	}

	// Calculate total IPs from all pools
	var totalIPs struct {
		Sum uint64
	}
	d.db.Model(&models.Pool{}).
		Select("COALESCE(SUM(total_ips), 0) as sum").
		Where("vpc_id = ?", vpc.ID).
		Scan(&totalIPs)

	// Calculate used IPs from all subnets
	var usedIPs struct {
		Sum uint64
	}
	d.db.Model(&models.Subnet{}).
		Select("COALESCE(SUM(size), 0) as sum").
		Where("vpc_id = ?", vpc.ID).
		Scan(&usedIPs)

	// Count pools
	var poolCount int64
	d.db.Model(&models.Pool{}).Where("vpc_id = ?", vpc.ID).Count(&poolCount)

	vpcStats := &models.VPCWithStats{
		VPC:       *vpc,
		TotalIPs:  uint32(totalIPs.Sum),
		UsedIPs:   uint32(usedIPs.Sum),
		PoolCount: int(poolCount),
	}

	vpcStats.AvailableIPs = vpcStats.TotalIPs - vpcStats.UsedIPs
	vpcStats.Utilization = vpcStats.CalculateUtilization()

	return vpcStats, nil
}

// Pool Operations

// CreatePool creates a new IP pool in a VPC
func (d *GormDatabase) CreatePool(pool *models.Pool) error {
	result := d.db.Create(pool)
	if result.Error != nil {
		return fmt.Errorf("failed to create pool: %w", result.Error)
	}
	return nil
}

// GetPoolByName retrieves a pool by name within a VPC
func (d *GormDatabase) GetPoolByName(vpcName, poolName string) (*models.Pool, error) {
	vpc, err := d.GetVPCByName(vpcName)
	if err != nil {
		return nil, err
	}

	var pool models.Pool
	result := d.db.Where("vpc_id = ? AND name = ?", vpc.ID, poolName).First(&pool)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("pool '%s' not found in VPC '%s'", poolName, vpcName)
		}
		return nil, fmt.Errorf("failed to get pool: %w", result.Error)
	}

	return &pool, nil
}

// ListPoolsByVPC retrieves all pools for a VPC
func (d *GormDatabase) ListPoolsByVPC(vpcName string) ([]models.Pool, error) {
	vpc, err := d.GetVPCByName(vpcName)
	if err != nil {
		return nil, err
	}

	var pools []models.Pool
	result := d.db.Where("vpc_id = ?", vpc.ID).Order("name").Find(&pools)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to list pools: %w", result.Error)
	}

	return pools, nil
}

// DeletePool deletes a pool (only if no subnets exist)
func (d *GormDatabase) DeletePool(vpcName, poolName string) error {
	pool, err := d.GetPoolByName(vpcName, poolName)
	if err != nil {
		return err
	}

	// Check if any subnets exist in this pool
	var count int64
	d.db.Model(&models.Subnet{}).Where("pool_id = ?", pool.ID).Count(&count)
	if count > 0 {
		return fmt.Errorf("cannot delete pool '%s': %d subnet(s) still exist", poolName, count)
	}

	// Delete the pool
	result := d.db.Delete(pool)
	if result.Error != nil {
		return fmt.Errorf("failed to delete pool: %w", result.Error)
	}

	return nil
}

// GetPoolWithStats retrieves a pool with utilization statistics
func (d *GormDatabase) GetPoolWithStats(vpcName, poolName string) (*models.PoolWithStats, error) {
	pool, err := d.GetPoolByName(vpcName, poolName)
	if err != nil {
		return nil, err
	}

	// Calculate used IPs
	var usedIPs struct {
		Sum uint64
	}
	d.db.Model(&models.Subnet{}).
		Select("COALESCE(SUM(size), 0) as sum").
		Where("pool_id = ?", pool.ID).
		Scan(&usedIPs)

	poolStats := &models.PoolWithStats{
		Pool:    *pool,
		UsedIPs: uint32(usedIPs.Sum),
	}

	poolStats.AvailableIPs = poolStats.TotalIPs - poolStats.UsedIPs
	poolStats.Utilization = poolStats.CalculateUtilization()

	return poolStats, nil
}

// Subnet Operations

// CreateSubnet creates a new subnet
func (d *GormDatabase) CreateSubnet(subnet *models.Subnet) error {
	result := d.db.Create(subnet)
	if result.Error != nil {
		return fmt.Errorf("failed to create subnet: %w", result.Error)
	}
	return nil
}

// GetSubnetByName retrieves a subnet by name
func (d *GormDatabase) GetSubnetByName(vpcName, subnetName string) (*models.Subnet, error) {
	vpc, err := d.GetVPCByName(vpcName)
	if err != nil {
		return nil, err
	}

	var subnet models.Subnet
	result := d.db.Where("vpc_id = ? AND name = ?", vpc.ID, subnetName).First(&subnet)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("subnet '%s' not found in VPC '%s'", subnetName, vpcName)
		}
		return nil, fmt.Errorf("failed to get subnet: %w", result.Error)
	}

	return &subnet, nil
}

// ListSubnetsByVPC retrieves all subnets for a VPC
func (d *GormDatabase) ListSubnetsByVPC(vpcName string) ([]models.Subnet, error) {
	vpc, err := d.GetVPCByName(vpcName)
	if err != nil {
		return nil, err
	}

	var subnets []models.Subnet
	result := d.db.Where("vpc_id = ?", vpc.ID).Order("ip_start").Find(&subnets)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to list subnets: %w", result.Error)
	}

	return subnets, nil
}

// ListSubnetsByPool retrieves all subnets for a specific pool
func (d *GormDatabase) ListSubnetsByPool(vpcName, poolName string) ([]models.Subnet, error) {
	pool, err := d.GetPoolByName(vpcName, poolName)
	if err != nil {
		return nil, err
	}

	var subnets []models.Subnet
	result := d.db.Where("pool_id = ?", pool.ID).Order("ip_start").Find(&subnets)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to list subnets: %w", result.Error)
	}

	return subnets, nil
}

// DeleteSubnet deletes a subnet
func (d *GormDatabase) DeleteSubnet(vpcName, subnetName string) error {
	subnet, err := d.GetSubnetByName(vpcName, subnetName)
	if err != nil {
		return err
	}

	result := d.db.Delete(subnet)
	if result.Error != nil {
		return fmt.Errorf("failed to delete subnet: %w", result.Error)
	}

	return nil
}
