# IPAM - Internet Protocol Address Management

A CLI-based IPAM tool for managing IPv4 address allocation across multiple VPCs with IP pools using a best-fit allocation algorithm with proper CIDR alignment.

## Features

- **VPC Management**: Create, list, show, and delete Virtual Private Clouds
- **IP Pool Management**: Create multiple IP pools within each VPC with different CIDR blocks
- **Pool-Based Allocation**: Allocate subnets from specific IP pools for better organization
- **Best-Fit Allocation**: Automatically allocates subnets using the smallest available gap within pools
- **CIDR Alignment**: Ensures all subnets are properly aligned to CIDR boundaries
- **Utilization Tracking**: Monitor IP usage across VPCs, pools, and subnets
- **Smart Suggestions**: Get helpful suggestions when allocation fails
- **Multi-Database Support**: Choose between SQLite (file-based) or PostgreSQL
- **Flexible Configuration**: YAML config file with environment variable override support
- **Interactive Setup**: Guided configuration wizard with `ipam setup` command
- **HTML Reports**: Generate beautiful, styled HTML reports with charts and visualizations (fully offline)
- **Database Abstraction**: GORM-based ORM for robust database operations
- **Safe Cascade Delete**: Force delete VPCs and Pools with dual-flag safety mechanism

## Installation

### Option 1: Download Pre-built Binary

Download the latest release for your platform:

```bash
# Linux AMD64
wget https://github.com/maclarensg/ipam/releases/latest/download/ipam-linux-amd64.tar.gz
tar xzf ipam-linux-amd64.tar.gz
chmod +x ipam-linux-amd64
sudo mv ipam-linux-amd64 /usr/local/bin/ipam

# Linux ARM64
wget https://github.com/maclarensg/ipam/releases/latest/download/ipam-linux-arm64.tar.gz
tar xzf ipam-linux-arm64.tar.gz
chmod +x ipam-linux-arm64
sudo mv ipam-linux-arm64 /usr/local/bin/ipam
```

**Note:** Pre-built binaries are currently available for Linux only. macOS users should use Docker or build from source (see Option 3 below).

### Option 2: Using Docker

```bash
# Pull the image
docker pull maclarensg/ipam:latest

# Run IPAM
docker run --rm -v ipam-data:/data maclarensg/ipam:latest --help
```

See [DOCKER.md](DOCKER.md) for detailed Docker usage.

### Option 3: Build from Source

```bash
# Clone the repository
git clone https://github.com/maclarensg/ipam.git
cd ipam

# Build the binary
go build -o ipam

# The binary is now ready to use
./ipam --help
```

## Testing

The project includes comprehensive test coverage with **122 test cases** covering all core functionality.

```bash
# Run all tests
go test ./...

# Run tests with coverage report
go test ./... -cover

# Run tests with verbose output
go test ./... -v
```

**Test Coverage:**
- Calculator utilities: 82-100%
- Validator: 100%
- Allocator (best-fit algorithm): 87-100%
- Database operations: 73.8%
- **Overall: 71.9%**

See [TESTING.md](TESTING.md) for detailed test documentation.

## Configuration

IPAM supports flexible database configuration through multiple methods.

### Initial Setup

When you first run IPAM, use the interactive setup wizard:

```bash
./ipam setup
```

This will guide you through:
1. Selecting your database type (SQLite or PostgreSQL)
2. Configuring connection details
3. Testing the database connection
4. Saving the configuration to `~/.ipam/config.yaml`

### Configuration File

The configuration is stored in YAML format at `~/.ipam/config.yaml`:

```yaml
database:
  type: sqlite  # or postgresql
  url: /home/user/.ipam/ipam.db  # or postgresql://user:pass@host:port/db
```

**SQLite Configuration:**
```yaml
database:
  type: sqlite
  url: /home/user/.ipam/ipam.db
```

**PostgreSQL Configuration:**
```yaml
database:
  type: postgresql
  url: postgresql://username:password@localhost:5432/ipam
```

### Environment Variables

Environment variables override the configuration file, useful for CI/CD or different environments:

```bash
# Set database type
export IPAM_DB_TYPE=postgresql

# Set database connection string
export IPAM_DB_URL=postgresql://postgres:postgres@localhost:5432/ipam

# Now run IPAM commands
./ipam vpc list
```

### Custom Config Location

Specify a different config file location:

```bash
./ipam --config /path/to/custom/config.yaml vpc list
```

### Auto-Migration

If you have an existing SQLite database at `~/.ipam/ipam.db`, IPAM will automatically:
1. Detect the existing database
2. Create a configuration file pointing to it
3. Migrate the schema to work with GORM

## Usage

### VPC Commands

#### Create a VPC
```bash
./ipam vpc create production
# Output: ✓ VPC 'production' created
#         ℹ  Use 'ipam pool create --vpc production --cidr <cidr> --name <pool-name>' to add IP pools
```

#### List all VPCs
```bash
./ipam vpc list
# Shows VPC name, pool count, total IPs, used IPs, and utilization
```

#### Show VPC details
```bash
./ipam vpc show production
# Shows aggregated stats from all pools and lists all pools in the VPC
```

#### Delete a VPC
```bash
./ipam vpc delete production
# Note: VPC can only be deleted if no pools exist
```

#### Force delete a VPC (cascade delete)
```bash
# Show warning and require confirmation
./ipam vpc delete production --force --yes
# ⚠️  WARNING: Force delete VPC 'production'
#    This will permanently delete:
#    • 2 pool(s)
#    • 15 subnet(s)
#    • 131,072 total IPs
#
# ✓ VPC 'production' and all its resources deleted
#   • Deleted 15 subnet(s)
#   • Deleted 2 pool(s)
#   • Freed 131,072 IPs
```

**Safety mechanism**:
- `--force` flag alone will NOT work - requires `--yes` flag for confirmation
- Shows detailed warning about what will be deleted before execution
- Prevents accidental data loss

### Pool Commands

#### Create an IP pool
```bash
./ipam pool create --vpc production --cidr 10.0.0.0/16 --name main-pool
# Output: ✓ Pool 'main-pool' created: 10.0.0.0/16 (65,536 IPs) in VPC 'production'
```

#### List pools in a VPC
```bash
./ipam pool list --vpc production
```

#### Show pool details
```bash
./ipam pool show --vpc production --name main-pool
```

#### Delete a pool
```bash
./ipam pool delete --vpc production --name main-pool
# Note: Pool can only be deleted if no subnets exist
```

#### Force delete a pool (cascade delete)
```bash
# Show warning and require confirmation
./ipam pool delete --vpc production --name main-pool --force --yes
# ⚠️  WARNING: Force delete pool 'main-pool' in VPC 'production'
#    This will permanently delete:
#    • 8 subnet(s)
#    • 2,048 used IPs
#
# ✓ Pool 'main-pool' and all its subnets deleted from VPC 'production'
#   • Deleted 8 subnet(s)
#   • Freed 2,048 IPs
```

**Safety mechanism**:
- `--force` flag alone will NOT work - requires `--yes` flag for confirmation
- Shows detailed warning about what will be deleted before execution
- Prevents accidental data loss

### Subnet Commands

#### Allocate a subnet from a pool
```bash
./ipam subnet allocate --vpc production --pool main-pool --prefix /27 --name web-tier
# Output: ✓ Allocated 10.0.0.0/27 as 'web-tier' from pool 'main-pool'
```

The allocation algorithm will:
- Find all available gaps in the specified pool
- Select the smallest gap that can accommodate the requested prefix
- Properly align the subnet to CIDR boundaries
- Prevent overlapping allocations

#### List subnets in a VPC
```bash
./ipam subnet list --vpc production
# Shows all subnets with their pool information
```

#### Show subnet details
```bash
./ipam subnet show --vpc production --name web-tier
```

#### Delete a subnet
```bash
./ipam subnet delete --vpc production --name web-tier
# Output: ✓ Subnet 'web-tier' deleted (32 IPs freed)
```

### Report Commands

#### VPC-wide report
```bash
./ipam report --vpc production
# Shows aggregated stats and all pools/subnets
```

#### Pool-specific report
```bash
./ipam report --vpc production --pool main-pool
# Shows detailed pool utilization and gaps
```

#### Detailed report with gaps
```bash
./ipam report --vpc production --pool main-pool --detailed
# Shows available gaps for allocation planning
```

#### Check if a specific prefix can be allocated
```bash
./ipam report --vpc production --pool main-pool --available /20
# Shows if prefix can fit and provides suggestions if not
```

#### Generate report for all VPCs
```bash
./ipam report all
# Shows comprehensive report for all VPCs, pools, and subnets
```

#### Generate HTML report
```bash
./ipam report all -o report.html
# Generates a beautiful, styled HTML report with charts and visualizations
# Output: ✓ HTML report generated: report.html
```

The HTML report includes:
- **Summary Dashboard**: Overview of all VPCs, pools, subnets, and IP utilization
- **Visual Charts**: Color-coded utilization bars and statistics
- **Hierarchical View**: All VPCs → Pools → Subnets in an organized layout
- **Responsive Design**: Beautiful gradient styling with modern UI
- **Fully Offline**: Single HTML file with embedded styles and Chart.js library (no internet required)

## Example Workflow

```bash
# 0. First-time setup (optional - auto-configures if skipped)
./ipam setup

# 1. Create a VPC
./ipam vpc create production

# 2. Create IP pools with different CIDR blocks
./ipam pool create --vpc production --cidr 10.0.0.0/16 --name main-pool
./ipam pool create --vpc production --cidr 172.16.0.0/16 --name secondary-pool

# 3. List pools
./ipam pool list --vpc production

# 4. Allocate subnets from specific pools
./ipam subnet allocate --vpc production --pool main-pool --prefix /27 --name web-tier
./ipam subnet allocate --vpc production --pool main-pool --prefix /27 --name app-tier
./ipam subnet allocate --vpc production --pool secondary-pool --prefix /24 --name db-tier

# 5. List allocated subnets (shows pool information)
./ipam subnet list --vpc production

# 6. Generate VPC-wide report
./ipam report --vpc production

# 7. Generate pool-specific report with gaps
./ipam report --vpc production --pool main-pool --detailed

# 8. Check if you can allocate a /20 from a specific pool
./ipam report --vpc production --pool main-pool --available /20

# 9. Try to allocate something too large (will fail with suggestions)
./ipam subnet allocate --vpc production --pool main-pool --prefix /15 --name huge-tier

# 10. Delete a subnet
./ipam subnet delete --vpc production --name app-tier

# 11. Allocate a new subnet (uses best-fit algorithm within the pool)
./ipam subnet allocate --vpc production --pool main-pool --prefix /25 --name new-tier

# 12. Generate comprehensive HTML report for all VPCs
./ipam report all -o ipam-report.html

# 13. Force delete a pool with all its subnets (requires confirmation)
./ipam pool delete --vpc production --name secondary-pool --force --yes

# 14. Force delete a VPC with all pools and subnets (requires confirmation)
./ipam vpc delete production --force --yes
```

## Best-Fit Algorithm

The pool-based allocation algorithm:

1. **Finds all available gaps** in the specified pool by analyzing existing subnet allocations
2. **Calculates alignment** requirements based on the requested prefix length
3. **Filters candidates** by finding gaps that can accommodate the aligned subnet
4. **Selects the smallest gap** that fits the request (best-fit strategy)
5. **Validates** that the allocation doesn't overlap with existing subnets within the pool

### Alignment Example

For a /25 subnet (128 IPs):
- Alignment boundary: 128
- If gap starts at 10.0.0.64, allocation starts at 10.0.0.128 (next aligned address)
- Ensures proper CIDR notation and routing efficiency

## Database

IPAM supports multiple database backends:

### SQLite (Default)
File-based database, ideal for single-user scenarios and development:
- **Default location**: `~/.ipam/ipam.db`
- **Configuration**: Automatically configured on first run
- **Use case**: Local development, single server deployments

### PostgreSQL
Production-ready relational database for multi-user and enterprise scenarios:
- **Configuration**: Use `ipam setup` or manual YAML config
- **Connection string format**: `postgresql://username:password@host:port/database`
- **Use case**: Production environments, multiple users, high availability

### Configuration Methods

1. **Interactive setup** (recommended):
   ```bash
   ./ipam setup
   ```

2. **Configuration file** (`~/.ipam/config.yaml`):
   ```yaml
   database:
     type: postgresql
     url: postgresql://user:pass@localhost:5432/ipam
   ```

3. **Environment variables** (highest priority):
   ```bash
   export IPAM_DB_TYPE=postgresql
   export IPAM_DB_URL=postgresql://user:pass@localhost:5432/ipam
   ```

4. **Custom config location**:
   ```bash
   ./ipam --config /path/to/config.yaml vpc list
   ```

## Error Handling

The tool provides clear error messages:

- **Invalid CIDR**: "invalid CIDR notation: 10.0.0/16 (expected format: x.x.x.x/y)"
- **VPC not found**: "VPC 'production' not found"
- **Pool not found**: "pool 'main-pool' not found in VPC 'production'"
- **Duplicate names**: "subnet name 'web-tier' already exists in VPC 'production'"
- **Insufficient space**: Shows suggestions for prefix sizes that CAN be allocated from the pool
- **VPC deletion**: "cannot delete VPC 'production': 2 pool(s) still exist"
- **Pool deletion**: "cannot delete pool 'main-pool': 5 subnet(s) still exist"
- **Force delete without confirmation**: "--force requires --yes flag to confirm cascade delete. This action cannot be undone!"

## Architecture

```
ipam/
├── main.go                    # Entry point
├── cmd/
│   ├── root.go               # Root command and config/database initialization
│   ├── setup.go              # Interactive database setup wizard
│   ├── vpc.go                # VPC commands (create, list, show, delete)
│   ├── pool.go               # Pool commands (create, list, show, delete)
│   ├── subnet.go             # Subnet commands (allocate, list, show, delete)
│   └── report.go             # Reporting commands (text and HTML reports)
├── internal/
│   ├── config/
│   │   ├── config.go         # YAML configuration management
│   │   └── config_test.go    # Configuration tests
│   ├── db/
│   │   ├── interface.go      # Database interface definition
│   │   ├── database_gorm.go  # GORM implementation (SQLite & PostgreSQL)
│   │   └── database_test.go  # Database tests
│   ├── report/
│   │   └── html.go           # HTML report generator with styling
│   ├── ipam/
│   │   ├── calculator.go     # IP ↔ Int conversion, CIDR calculations
│   │   ├── allocator.go      # Pool-based best-fit allocation algorithm
│   │   └── validator.go      # Overlap detection and validation
│   └── models/
│       ├── vpc.go            # VPC data model with GORM tags
│       ├── pool.go           # Pool data model with GORM tags
│       └── subnet.go         # Subnet data model with GORM tags
└── README.md
```

### Database Schema

```sql
VPCs (1) → (N) Pools (1) → (N) Subnets
├── vpcs: id, name, created_at
├── pools: id, vpc_id, name, cidr, ip_start, ip_end, total_ips, created_at
└── subnets: id, vpc_id, pool_id, name, cidr, ip_start, ip_end, prefix_length, size, created_at
```

## Testing

The tool has been tested with:

- ✓ VPC creation and pool management
- ✓ Multiple IP pools with different CIDR blocks per VPC
- ✓ Pool-based subnet allocations with different prefix sizes
- ✓ Best-fit algorithm selecting smallest available gaps within pools
- ✓ CIDR alignment verification
- ✓ Overlap prevention within pools
- ✓ Deletion constraints (VPC with pools cannot be deleted, pools with subnets cannot be deleted)
- ✓ Pool-specific and VPC-wide reporting
- ✓ Error messages with helpful suggestions
- ✓ Edge cases (invalid CIDR, duplicate names, not found errors)
- ✓ Utilization calculations and aggregated reporting across pools

## Requirements

- Go 1.21 or later
- SQLite3 or PostgreSQL database (optional - PostgreSQL for production use)

## Dependencies

Core Dependencies:
- `github.com/spf13/cobra` - CLI framework
- `gorm.io/gorm` - ORM library for database operations
- `gorm.io/driver/sqlite` - SQLite driver for GORM
- `gorm.io/driver/postgres` - PostgreSQL driver for GORM
- `gopkg.in/yaml.v3` - YAML configuration file support

The HTML reports use Chart.js (embedded inline) for visualizations.

## License

This is a demonstration project built according to the IPAM specification.
