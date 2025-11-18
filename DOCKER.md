# Docker Usage Guide

## Quick Start

### Pull from Docker Hub

```bash
docker pull maclarensg/ipam:latest
```

### Run with Docker

```bash
# Get help
docker run --rm maclarensg/ipam:latest --help

# Create a VPC (with persistent data)
docker run --rm -v ipam-data:/data maclarensg/ipam:latest \
  vpc create production

# Create an IP pool
docker run --rm -v ipam-data:/data maclarensg/ipam:latest \
  pool create --vpc production --cidr 10.0.0.0/16 --name main-pool

# List VPCs
docker run --rm -v ipam-data:/data maclarensg/ipam:latest \
  vpc list

# Allocate a subnet from a pool
docker run --rm -v ipam-data:/data maclarensg/ipam:latest \
  subnet allocate --vpc production --pool main-pool --prefix /27 --name web-tier

# Generate VPC report
docker run --rm -v ipam-data:/data maclarensg/ipam:latest \
  report --vpc production

# Generate pool-specific report
docker run --rm -v ipam-data:/data maclarensg/ipam:latest \
  report --vpc production --pool main-pool --detailed
```

## Using Docker Compose

Create a `docker-compose.yml`:

```yaml
version: '3.8'

services:
  ipam:
    image: maclarensg/ipam:latest
    volumes:
      - ipam-data:/data
    environment:
      - IPAM_DB_PATH=/data/ipam.db
    command: ["--help"]

volumes:
  ipam-data:
```

Run commands:

```bash
# Create VPC
docker-compose run --rm ipam vpc create production

# Create pool
docker-compose run --rm ipam pool create --vpc production --cidr 10.0.0.0/16 --name main-pool

# List VPCs
docker-compose run --rm ipam vpc list
```

## Volume Management

### Data Persistence

The container stores the SQLite database in `/data/ipam.db`. To persist data:

```bash
# Using named volume (recommended)
docker run -v ipam-data:/data maclarensg/ipam:latest vpc list

# Using bind mount
docker run -v $(pwd)/data:/data maclarensg/ipam:latest vpc list

# Using host path
docker run -v /path/to/data:/data maclarensg/ipam:latest vpc list
```

### Backup Database

```bash
# Copy database from container to host
docker run --rm -v ipam-data:/data -v $(pwd):/backup alpine \
  cp /data/ipam.db /backup/ipam-backup.db

# Restore database
docker run --rm -v ipam-data:/data -v $(pwd):/backup alpine \
  cp /backup/ipam-backup.db /data/ipam.db
```

## Multi-Architecture Support

The Docker image supports multiple architectures:
- `linux/amd64` (Intel/AMD 64-bit)
- `linux/arm64` (ARM 64-bit, Apple Silicon, Raspberry Pi)

Docker will automatically pull the correct image for your platform.

## Building Locally

```bash
# Build for your platform
docker build -t ipam:local .

# Build multi-platform (requires buildx)
docker buildx build --platform linux/amd64,linux/arm64 -t ipam:local .
```

## Environment Variables

- `IPAM_DB_PATH`: Path to SQLite database (default: `/data/ipam.db`)

## Security

- Container runs as non-root user (UID 1000)
- Uses minimal Alpine Linux base image
- Static binary with no external dependencies
- Regular security updates

## Examples

### Initialize a new IPAM setup

```bash
# Create volume
docker volume create ipam-data

# Create VPCs
docker run --rm -v ipam-data:/data maclarensg/ipam:latest \
  vpc create production

docker run --rm -v ipam-data:/data maclarensg/ipam:latest \
  vpc create staging

# Create pools for production VPC
docker run --rm -v ipam-data:/data maclarensg/ipam:latest \
  pool create --vpc production --cidr 10.0.0.0/16 --name main-pool

docker run --rm -v ipam-data:/data maclarensg/ipam:latest \
  pool create --vpc production --cidr 172.16.0.0/16 --name secondary-pool

# Create pool for staging VPC  
docker run --rm -v ipam-data:/data maclarensg/ipam:latest \
  pool create --vpc staging --cidr 192.168.0.0/16 --name staging-pool

# Allocate subnets from specific pools
docker run --rm -v ipam-data:/data maclarensg/ipam:latest \
  subnet allocate --vpc production --pool main-pool --prefix /24 --name web

docker run --rm -v ipam-data:/data maclarensg/ipam:latest \
  subnet allocate --vpc production --pool main-pool --prefix /24 --name app

docker run --rm -v ipam-data:/data maclarensg/ipam:latest \
  subnet allocate --vpc production --pool secondary-pool --prefix /24 --name db

# View VPC report
docker run --rm -v ipam-data:/data maclarensg/ipam:latest \
  report --vpc production

# View pool-specific report
docker run --rm -v ipam-data:/data maclarensg/ipam:latest \
  report --vpc production --pool main-pool --detailed
```

### Shell alias for convenience

Add to your `.bashrc` or `.zshrc`:

```bash
alias ipam='docker run --rm -v ipam-data:/data maclarensg/ipam:latest'
```

Then use like a native command:

```bash
ipam vpc list
ipam pool create --vpc production --cidr 10.0.0.0/16 --name main-pool
ipam subnet allocate --vpc production --pool main-pool --prefix /27 --name api
ipam report --vpc production
ipam report --vpc production --pool main-pool
```

## Troubleshooting

### Permission issues

If you encounter permission errors:

```bash
# Fix ownership of data directory
docker run --rm -v ipam-data:/data alpine chown -R 1000:1000 /data
```

### Database locked errors

Ensure only one container accesses the database at a time. SQLite doesn't support concurrent writers.

### Inspect database

```bash
# Interactive shell with database access
docker run --rm -it -v ipam-data:/data alpine sh

# Inside container:
ls -la /data/
```

## Release Tags

Images are tagged with:
- `latest` - Latest release
- `vX.Y.Z` - Specific version (e.g., `v1.0.0`)
- `vX.Y` - Minor version (e.g., `v1.0`)
- `vX` - Major version (e.g., `v1`)

Example:
```bash
docker pull maclarensg/ipam:v1.0.0
docker pull maclarensg/ipam:v1.0
docker pull maclarensg/ipam:v1
docker pull maclarensg/ipam:latest
```
