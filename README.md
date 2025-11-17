# IPAM - Internet Protocol Address Management

A CLI-based IPAM tool for managing IPv4 address allocation across multiple VPCs using a best-fit allocation algorithm with proper CIDR alignment.

## Features

- **VPC Management**: Create, list, show, and delete Virtual Private Clouds
- **Best-Fit Allocation**: Automatically allocates subnets using the smallest available gap
- **CIDR Alignment**: Ensures all subnets are properly aligned to CIDR boundaries
- **Utilization Tracking**: Monitor IP usage across VPCs and subnets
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

# macOS AMD64
wget https://github.com/maclarensg/ipam/releases/latest/download/ipam-darwin-amd64.tar.gz
tar xzf ipam-darwin-amd64.tar.gz
chmod +x ipam-darwin-amd64
sudo mv ipam-darwin-amd64 /usr/local/bin/ipam

# macOS ARM64 (Apple Silicon)
wget https://github.com/maclarensg/ipam/releases/latest/download/ipam-darwin-arm64.tar.gz
tar xzf ipam-darwin-arm64.tar.gz
chmod +x ipam-darwin-arm64
sudo mv ipam-darwin-arm64 /usr/local/bin/ipam
```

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
./ipam vpc create 10.0.0.0/16 production
# Output: ✓ VPC 'production' created: 10.0.0.0/16 (65,536 IPs)
```

#### List all VPCs
```bash
./ipam vpc list
```

#### Show VPC details
```bash
./ipam vpc show production
```

#### Delete a VPC
```bash
./ipam vpc delete production
# Note: VPC can only be deleted if no subnets exist
```

### Subnet Commands

#### Allocate a subnet
```bash
./ipam subnet allocate --vpc production --prefix /27 --name web-tier
# Output: ✓ Allocated 10.0.0.0/27 as 'web-tier'
```

The allocation algorithm will:
- Find all available gaps in the VPC
- Select the smallest gap that can accommodate the requested prefix
- Properly align the subnet to CIDR boundaries
- Prevent overlapping allocations

#### List subnets in a VPC
```bash
./ipam subnet list --vpc production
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

#### Basic report
```bash
./ipam report --vpc production
```

#### Detailed report with gaps
```bash
./ipam report --vpc production --detailed
```

#### Check if a specific prefix can be allocated
```bash
./ipam report --vpc production --available /20
```

This will show how many allocations of that size are possible, or suggest alternatives if it can't fit.

## Example Workflow

```bash
# 1. Create a VPC
./ipam vpc create 10.0.0.0/16 production

# 2. Allocate some subnets
./ipam subnet allocate --vpc production --prefix /27 --name web-tier
./ipam subnet allocate --vpc production --prefix /27 --name app-tier
./ipam subnet allocate --vpc production --prefix /24 --name db-tier

# 3. List allocated subnets
./ipam subnet list --vpc production

# 4. Generate a report
./ipam report --vpc production --detailed

# 5. Check if you can allocate a /20
./ipam report --vpc production --available /20

# 6. Try to allocate something too large (will fail with suggestions)
./ipam subnet allocate --vpc production --prefix /15 --name huge-tier

# 7. Delete a subnet
./ipam subnet delete --vpc production --name app-tier

# 8. Allocate a new subnet (uses best-fit algorithm)
./ipam subnet allocate --vpc production --prefix /25 --name new-tier
```

## Best-Fit Algorithm

The allocation algorithm:

1. **Finds all available gaps** in the VPC by analyzing existing subnet allocations
2. **Calculates alignment** requirements based on the requested prefix length
3. **Filters candidates** by finding gaps that can accommodate the aligned subnet
4. **Selects the smallest gap** that fits the request (best-fit strategy)
5. **Validates** that the allocation doesn't overlap with existing subnets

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
- **Duplicate names**: "subnet name 'web-tier' already exists in VPC 'production'"
- **Insufficient space**: Shows suggestions for prefix sizes that CAN be allocated
- **VPC deletion**: "cannot delete VPC 'production': 3 subnet(s) still exist"

## Architecture

```
ipam/
├── main.go                    # Entry point
├── cmd/
│   ├── root.go               # Root command and database initialization
│   ├── vpc.go                # VPC commands (create, list, show, delete)
│   ├── subnet.go             # Subnet commands (allocate, list, show, delete)
│   └── report.go             # Reporting commands
├── internal/
│   ├── db/
│   │   └── database.go       # SQLite operations and CRUD
│   ├── ipam/
│   │   ├── calculator.go     # IP ↔ Int conversion, CIDR calculations
│   │   ├── allocator.go      # Best-fit allocation algorithm
│   │   └── validator.go      # Overlap detection and validation
│   └── models/
│       ├── vpc.go            # VPC data model
│       └── subnet.go         # Subnet data model
└── README.md
```

## Testing

The tool has been tested with:

- ✓ VPC creation with various CIDR notations
- ✓ Multiple subnet allocations with different prefix sizes
- ✓ Best-fit algorithm selecting smallest available gaps
- ✓ CIDR alignment verification
- ✓ Overlap prevention
- ✓ Deletion constraints (VPC with subnets cannot be deleted)
- ✓ Error messages with helpful suggestions
- ✓ Edge cases (invalid CIDR, duplicate names, not found errors)
- ✓ Utilization calculations and reporting

## Requirements

- Go 1.21 or later
- SQLite3 (via mattn/go-sqlite3)

## Dependencies

- `github.com/spf13/cobra` - CLI framework
- `github.com/mattn/go-sqlite3` - SQLite driver

## License

This is a demonstration project built according to the IPAM specification.
