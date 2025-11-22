package db

import (
	"database/sql"
	"fmt"
	"ipam/internal/models"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

// Database handles all database operations
type Database struct {
	db *sql.DB
}

// New creates a new Database instance and initializes the schema
func New(dbPath string) (*Database, error) {
	// Create directory if it doesn't exist
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	// Open database connection
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Enable foreign keys
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to enable foreign keys: %w", err)
	}

	database := &Database{db: db}

	// Initialize schema
	if err := database.initSchema(); err != nil {
		db.Close()
		return nil, err
	}

	return database, nil
}

// Close closes the database connection
func (d *Database) Close() error {
	return d.db.Close()
}

// initSchema creates the database tables if they don't exist
func (d *Database) initSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS vpcs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT UNIQUE NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS pools (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		vpc_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		cidr TEXT NOT NULL,
		ip_start INTEGER NOT NULL,
		ip_end INTEGER NOT NULL,
		total_ips INTEGER NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (vpc_id) REFERENCES vpcs(id) ON DELETE CASCADE,
		UNIQUE(vpc_id, name)
	);

	CREATE TABLE IF NOT EXISTS subnets (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		vpc_id INTEGER NOT NULL,
		pool_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		cidr TEXT NOT NULL,
		ip_start INTEGER NOT NULL,
		ip_end INTEGER NOT NULL,
		prefix_length INTEGER NOT NULL,
		size INTEGER NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (vpc_id) REFERENCES vpcs(id) ON DELETE CASCADE,
		FOREIGN KEY (pool_id) REFERENCES pools(id) ON DELETE CASCADE,
		UNIQUE(vpc_id, name)
	);

	CREATE INDEX IF NOT EXISTS idx_pools_vpc ON pools(vpc_id);
	CREATE INDEX IF NOT EXISTS idx_subnets_vpc ON subnets(vpc_id);
	CREATE INDEX IF NOT EXISTS idx_subnets_pool ON subnets(pool_id);
	CREATE INDEX IF NOT EXISTS idx_subnets_ip_range ON subnets(ip_start, ip_end);
	`

	_, err := d.db.Exec(schema)
	if err != nil {
		return fmt.Errorf("failed to initialize schema: %w", err)
	}

	return nil
}

// VPC Operations

// CreateVPC creates a new VPC
func (d *Database) CreateVPC(vpc *models.VPC) error {
	query := `
		INSERT INTO vpcs (name)
		VALUES (?)
	`

	result, err := d.db.Exec(query, vpc.Name)
	if err != nil {
		return fmt.Errorf("failed to create VPC: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get VPC ID: %w", err)
	}

	vpc.ID = id
	return nil
}

// GetVPCByName retrieves a VPC by name
func (d *Database) GetVPCByName(name string) (*models.VPC, error) {
	query := `
		SELECT id, name, created_at
		FROM vpcs
		WHERE name = ?
	`

	vpc := &models.VPC{}
	err := d.db.QueryRow(query, name).Scan(
		&vpc.ID, &vpc.Name, &vpc.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("VPC '%s' not found", name)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get VPC: %w", err)
	}

	return vpc, nil
}

// GetVPCByID retrieves a VPC by ID
func (d *Database) GetVPCByID(id int64) (*models.VPC, error) {
	query := `
		SELECT id, name, created_at
		FROM vpcs
		WHERE id = ?
	`

	vpc := &models.VPC{}
	err := d.db.QueryRow(query, id).Scan(
		&vpc.ID, &vpc.Name, &vpc.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("VPC with ID %d not found", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get VPC: %w", err)
	}

	return vpc, nil
}

// ListVPCs retrieves all VPCs
func (d *Database) ListVPCs() ([]models.VPC, error) {
	query := `
		SELECT id, name, created_at
		FROM vpcs
		ORDER BY name
	`

	rows, err := d.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to list VPCs: %w", err)
	}
	defer rows.Close()

	var vpcs []models.VPC
	for rows.Next() {
		var vpc models.VPC
		err := rows.Scan(
			&vpc.ID, &vpc.Name, &vpc.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan VPC: %w", err)
		}
		vpcs = append(vpcs, vpc)
	}

	return vpcs, nil
}

// DeleteVPC deletes a VPC (only if no pools exist)
func (d *Database) DeleteVPC(name string) error {
	// First, get the VPC
	vpc, err := d.GetVPCByName(name)
	if err != nil {
		return err
	}

	// Check if any pools exist
	var count int
	err = d.db.QueryRow("SELECT COUNT(*) FROM pools WHERE vpc_id = ?", vpc.ID).Scan(&count)
	if err != nil {
		return fmt.Errorf("failed to check for pools: %w", err)
	}

	if count > 0 {
		return fmt.Errorf("cannot delete VPC '%s': %d pool(s) still exist", name, count)
	}

	// Delete the VPC
	_, err = d.db.Exec("DELETE FROM vpcs WHERE id = ?", vpc.ID)
	if err != nil {
		return fmt.Errorf("failed to delete VPC: %w", err)
	}

	return nil
}

// GetVPCWithStats retrieves a VPC with aggregated utilization statistics from all pools
func (d *Database) GetVPCWithStats(name string) (*models.VPCWithStats, error) {
	vpc, err := d.GetVPCByName(name)
	if err != nil {
		return nil, err
	}

	// Calculate total IPs from all pools
	var totalIPs sql.NullInt64
	query := `
		SELECT SUM(total_ips) FROM pools WHERE vpc_id = ?
	`
	err = d.db.QueryRow(query, vpc.ID).Scan(&totalIPs)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate total IPs: %w", err)
	}

	// Calculate used IPs from all subnets
	var usedIPs sql.NullInt64
	query = `
		SELECT SUM(size) FROM subnets WHERE vpc_id = ?
	`
	err = d.db.QueryRow(query, vpc.ID).Scan(&usedIPs)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate used IPs: %w", err)
	}

	// Count pools
	var poolCount int
	err = d.db.QueryRow("SELECT COUNT(*) FROM pools WHERE vpc_id = ?", vpc.ID).Scan(&poolCount)
	if err != nil {
		return nil, fmt.Errorf("failed to count pools: %w", err)
	}

	vpcStats := &models.VPCWithStats{
		VPC:       *vpc,
		TotalIPs:  uint32(totalIPs.Int64),
		UsedIPs:   uint32(usedIPs.Int64),
		PoolCount: poolCount,
	}

	vpcStats.AvailableIPs = vpcStats.TotalIPs - vpcStats.UsedIPs
	vpcStats.Utilization = vpcStats.CalculateUtilization()

	return vpcStats, nil
}

// Pool Operations

// CreatePool creates a new IP pool in a VPC
func (d *Database) CreatePool(pool *models.Pool) error {
	query := `
		INSERT INTO pools (vpc_id, name, cidr, ip_start, ip_end, total_ips)
		VALUES (?, ?, ?, ?, ?, ?)
	`

	result, err := d.db.Exec(query, pool.VPCID, pool.Name, pool.CIDR, pool.IPStart, pool.IPEnd, pool.TotalIPs)
	if err != nil {
		return fmt.Errorf("failed to create pool: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get pool ID: %w", err)
	}

	pool.ID = id
	return nil
}

// GetPoolByName retrieves a pool by name within a VPC
func (d *Database) GetPoolByName(vpcName, poolName string) (*models.Pool, error) {
	vpc, err := d.GetVPCByName(vpcName)
	if err != nil {
		return nil, err
	}

	query := `
		SELECT id, vpc_id, name, cidr, ip_start, ip_end, total_ips, created_at
		FROM pools
		WHERE vpc_id = ? AND name = ?
	`

	pool := &models.Pool{}
	err = d.db.QueryRow(query, vpc.ID, poolName).Scan(
		&pool.ID, &pool.VPCID, &pool.Name, &pool.CIDR, &pool.IPStart, &pool.IPEnd, &pool.TotalIPs, &pool.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("pool '%s' not found in VPC '%s'", poolName, vpcName)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get pool: %w", err)
	}

	return pool, nil
}

// GetPoolByID retrieves a pool by ID
func (d *Database) GetPoolByID(id int64) (*models.Pool, error) {
	query := `
		SELECT id, vpc_id, name, cidr, ip_start, ip_end, total_ips, created_at
		FROM pools
		WHERE id = ?
	`

	pool := &models.Pool{}
	err := d.db.QueryRow(query, id).Scan(
		&pool.ID, &pool.VPCID, &pool.Name, &pool.CIDR, &pool.IPStart, &pool.IPEnd, &pool.TotalIPs, &pool.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("pool with ID %d not found", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get pool: %w", err)
	}

	return pool, nil
}

// ListPoolsByVPC retrieves all pools for a VPC
func (d *Database) ListPoolsByVPC(vpcName string) ([]models.Pool, error) {
	vpc, err := d.GetVPCByName(vpcName)
	if err != nil {
		return nil, err
	}

	query := `
		SELECT id, vpc_id, name, cidr, ip_start, ip_end, total_ips, created_at
		FROM pools
		WHERE vpc_id = ?
		ORDER BY name
	`

	rows, err := d.db.Query(query, vpc.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to list pools: %w", err)
	}
	defer rows.Close()

	var pools []models.Pool
	for rows.Next() {
		var pool models.Pool
		err := rows.Scan(
			&pool.ID, &pool.VPCID, &pool.Name, &pool.CIDR, &pool.IPStart, &pool.IPEnd, &pool.TotalIPs, &pool.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan pool: %w", err)
		}
		pools = append(pools, pool)
	}

	return pools, nil
}

// DeletePool deletes a pool (only if no subnets exist)
func (d *Database) DeletePool(vpcName, poolName string) error {
	pool, err := d.GetPoolByName(vpcName, poolName)
	if err != nil {
		return err
	}

	// Check if any subnets exist in this pool
	var count int
	err = d.db.QueryRow("SELECT COUNT(*) FROM subnets WHERE pool_id = ?", pool.ID).Scan(&count)
	if err != nil {
		return fmt.Errorf("failed to check for subnets: %w", err)
	}

	if count > 0 {
		return fmt.Errorf("cannot delete pool '%s': %d subnet(s) still exist", poolName, count)
	}

	// Delete the pool
	_, err = d.db.Exec("DELETE FROM pools WHERE id = ?", pool.ID)
	if err != nil {
		return fmt.Errorf("failed to delete pool: %w", err)
	}

	return nil
}

// GetPoolWithStats retrieves a pool with utilization statistics
func (d *Database) GetPoolWithStats(vpcName, poolName string) (*models.PoolWithStats, error) {
	pool, err := d.GetPoolByName(vpcName, poolName)
	if err != nil {
		return nil, err
	}

	// Calculate used IPs
	var usedIPs sql.NullInt64
	query := `
		SELECT SUM(size) FROM subnets WHERE pool_id = ?
	`
	err = d.db.QueryRow(query, pool.ID).Scan(&usedIPs)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate used IPs: %w", err)
	}

	poolStats := &models.PoolWithStats{
		Pool:    *pool,
		UsedIPs: uint32(usedIPs.Int64),
	}

	poolStats.AvailableIPs = poolStats.TotalIPs - poolStats.UsedIPs
	poolStats.Utilization = poolStats.CalculateUtilization()

	return poolStats, nil
}

// Subnet Operations

// CreateSubnet creates a new subnet
func (d *Database) CreateSubnet(subnet *models.Subnet) error {
	query := `
		INSERT INTO subnets (vpc_id, pool_id, name, cidr, ip_start, ip_end, prefix_length, size)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`

	result, err := d.db.Exec(query,
		subnet.VPCID, subnet.PoolID, subnet.Name, subnet.CIDR,
		subnet.IPStart, subnet.IPEnd, subnet.PrefixLength, subnet.Size,
	)
	if err != nil {
		return fmt.Errorf("failed to create subnet: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get subnet ID: %w", err)
	}

	subnet.ID = id
	return nil
}

// GetSubnetByName retrieves a subnet by name
func (d *Database) GetSubnetByName(vpcName, subnetName string) (*models.Subnet, error) {
	vpc, err := d.GetVPCByName(vpcName)
	if err != nil {
		return nil, err
	}

	query := `
		SELECT id, vpc_id, pool_id, name, cidr, ip_start, ip_end, prefix_length, size, created_at
		FROM subnets
		WHERE vpc_id = ? AND name = ?
	`

	subnet := &models.Subnet{}
	err = d.db.QueryRow(query, vpc.ID, subnetName).Scan(
		&subnet.ID, &subnet.VPCID, &subnet.PoolID, &subnet.Name, &subnet.CIDR,
		&subnet.IPStart, &subnet.IPEnd, &subnet.PrefixLength, &subnet.Size, &subnet.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("subnet '%s' not found in VPC '%s'", subnetName, vpcName)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get subnet: %w", err)
	}

	return subnet, nil
}

// ListSubnetsByVPC retrieves all subnets for a VPC
func (d *Database) ListSubnetsByVPC(vpcName string) ([]models.Subnet, error) {
	vpc, err := d.GetVPCByName(vpcName)
	if err != nil {
		return nil, err
	}

	query := `
		SELECT id, vpc_id, pool_id, name, cidr, ip_start, ip_end, prefix_length, size, created_at
		FROM subnets
		WHERE vpc_id = ?
		ORDER BY ip_start
	`

	rows, err := d.db.Query(query, vpc.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to list subnets: %w", err)
	}
	defer rows.Close()

	var subnets []models.Subnet
	for rows.Next() {
		var subnet models.Subnet
		err := rows.Scan(
			&subnet.ID, &subnet.VPCID, &subnet.PoolID, &subnet.Name, &subnet.CIDR,
			&subnet.IPStart, &subnet.IPEnd, &subnet.PrefixLength, &subnet.Size, &subnet.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan subnet: %w", err)
		}
		subnets = append(subnets, subnet)
	}

	return subnets, nil
}

// ListSubnetsByPool retrieves all subnets for a specific pool
func (d *Database) ListSubnetsByPool(vpcName, poolName string) ([]models.Subnet, error) {
	pool, err := d.GetPoolByName(vpcName, poolName)
	if err != nil {
		return nil, err
	}

	query := `
		SELECT id, vpc_id, pool_id, name, cidr, ip_start, ip_end, prefix_length, size, created_at
		FROM subnets
		WHERE pool_id = ?
		ORDER BY ip_start
	`

	rows, err := d.db.Query(query, pool.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to list subnets: %w", err)
	}
	defer rows.Close()

	var subnets []models.Subnet
	for rows.Next() {
		var subnet models.Subnet
		err := rows.Scan(
			&subnet.ID, &subnet.VPCID, &subnet.PoolID, &subnet.Name, &subnet.CIDR,
			&subnet.IPStart, &subnet.IPEnd, &subnet.PrefixLength, &subnet.Size, &subnet.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan subnet: %w", err)
		}
		subnets = append(subnets, subnet)
	}

	return subnets, nil
}

// DeleteSubnet deletes a subnet
func (d *Database) DeleteSubnet(vpcName, subnetName string) error {
	subnet, err := d.GetSubnetByName(vpcName, subnetName)
	if err != nil {
		return err
	}

	_, err = d.db.Exec("DELETE FROM subnets WHERE id = ?", subnet.ID)
	if err != nil {
		return fmt.Errorf("failed to delete subnet: %w", err)
	}

	return nil
}
