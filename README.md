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
- **SQLite Backend**: Persistent storage in a single database file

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

## Example Workflow

```bash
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

The tool uses SQLite for persistent storage. By default, the database is located at:
- `~/.ipam/ipam.db`

You can specify a different location using the `--db` flag:
```bash
./ipam --db ./custom.db vpc list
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

## Architecture

```
ipam/
├── main.go                    # Entry point
├── cmd/
│   ├── root.go               # Root command and database initialization
│   ├── vpc.go                # VPC commands (create, list, show, delete)
│   ├── pool.go               # Pool commands (create, list, show, delete)
│   ├── subnet.go             # Subnet commands (allocate, list, show, delete)
│   └── report.go             # Reporting commands (VPC and pool reports)
├── internal/
│   ├── db/
│   │   └── database.go       # SQLite operations and CRUD (VPC, Pool, Subnet)
│   ├── ipam/
│   │   ├── calculator.go     # IP ↔ Int conversion, CIDR calculations
│   │   ├── allocator.go      # Pool-based best-fit allocation algorithm
│   │   └── validator.go      # Overlap detection and validation
│   └── models/
│       ├── vpc.go            # VPC data model (contains pools)
│       ├── pool.go           # Pool data model (contains subnets)
│       └── subnet.go         # Subnet data model (belongs to pool)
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
- SQLite3 (via mattn/go-sqlite3)

## Dependencies

- `github.com/spf13/cobra` - CLI framework
- `github.com/mattn/go-sqlite3` - SQLite driver

## License

This is a demonstration project built according to the IPAM specification.
