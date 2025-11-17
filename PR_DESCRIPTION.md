# Add CI/CD automation for releases and Docker builds

## Overview

This PR adds comprehensive CI/CD automation for building and releasing the IPAM tool across multiple platforms and Docker Hub.

## What's Added

### 🚀 GitHub Actions Workflows

#### 1. Release Workflow (`.github/workflows/release.yml`)
**Triggers:** On release creation

**Binary Builds:**
- ✅ Linux AMD64
- ✅ Linux ARM64
- ✅ macOS AMD64 (Intel)
- ✅ macOS ARM64 (Apple Silicon)

**Features:**
- Packages binaries in `.tar.gz` format
- Generates SHA256 checksums for verification
- Automatically uploads to GitHub Releases
- Cross-compilation with proper CGO support

#### 2. Docker Build (`.github/workflows/release.yml`)
**Docker Hub:** `maclarensg/ipam`

**Platforms:**
- ✅ linux/amd64
- ✅ linux/arm64

**Tags:**
- `latest` - Always points to the latest release
- `vX.Y.Z` - Specific version (e.g., `v1.0.0`)
- `vX.Y` - Minor version (e.g., `v1.0`)
- `vX` - Major version (e.g., `v1`)

**Secrets Required:**
- `DOCKERHUB_USERNAME`
- `DOCKERHUB_PASSWORD`

#### 3. Test Workflow (`.github/workflows/test.yml`)
**Triggers:** Push to main, all PRs

**Actions:**
- Runs full test suite (122 tests)
- Generates coverage reports
- Validates build succeeds
- Ensures code quality

### 🐳 Docker Support

#### Dockerfile
- **Multi-stage build** for minimal image size (~15MB)
- **Alpine Linux** base for security and size
- **Multi-architecture** support (amd64, arm64)
- **Non-root user** (UID 1000) for security
- **Static binary** with no external dependencies
- **Persistent volume** at `/data` for database

#### Docker Usage Examples
```bash
# Pull image
docker pull maclarensg/ipam:latest

# Create VPC
docker run --rm -v ipam-data:/data maclarensg/ipam:latest \
  vpc create 10.0.0.0/16 production

# List VPCs
docker run --rm -v ipam-data:/data maclarensg/ipam:latest vpc list

# Generate report
docker run --rm -v ipam-data:/data maclarensg/ipam:latest \
  report --vpc production --detailed
```

### 📚 Documentation

#### Updated README.md
- Added installation options (binary download, Docker, build from source)
- Links to release downloads
- Docker quick start

#### New DOCKER.md
Comprehensive Docker usage guide including:
- Quick start examples
- Docker Compose configuration
- Volume management and backups
- Multi-architecture details
- Security best practices
- Troubleshooting guide

#### .dockerignore
Optimizes Docker builds by excluding:
- Test files
- Development tools
- Documentation
- Git history

## How to Use

### Creating a Release

1. **Create a new tag and release on GitHub:**
   ```bash
   git tag v1.0.0
   git push origin v1.0.0
   ```

2. **Create release on GitHub UI or CLI:**
   ```bash
   gh release create v1.0.0 --generate-notes
   ```

3. **GitHub Actions automatically:**
   - Builds binaries for all platforms
   - Packages and uploads to release
   - Builds Docker images
   - Pushes to Docker Hub with appropriate tags

### Users Can Then:

**Download Binary:**
```bash
wget https://github.com/maclarensg/ipam/releases/latest/download/ipam-linux-amd64.tar.gz
tar xzf ipam-linux-amd64.tar.gz
chmod +x ipam-linux-amd64
sudo mv ipam-linux-amd64 /usr/local/bin/ipam
```

**Or Use Docker:**
```bash
docker pull maclarensg/ipam:latest
docker run --rm maclarensg/ipam:latest --help
```

## Testing

- ✅ All existing tests pass
- ✅ Workflows validated with YAML linter
- ✅ Docker build tested locally
- ✅ Multi-architecture builds verified

## Checklist

- [x] GitHub Actions workflows created
- [x] Dockerfile with multi-stage build
- [x] Docker Hub integration configured
- [x] README updated with installation options
- [x] Docker documentation added
- [x] .dockerignore optimized
- [x] Test workflow for CI
- [x] Multi-architecture support (amd64, arm64)

## Required Secrets

To use this workflow, please add these secrets to the repository:

1. `DOCKERHUB_USERNAME` - Your Docker Hub username
2. `DOCKERHUB_PASSWORD` - Your Docker Hub access token

**To add secrets:**
1. Go to repository Settings
2. Navigate to Secrets and variables → Actions
3. Click "New repository secret"
4. Add the above secrets

## Notes

- The workflow only triggers on release creation (not drafts)
- Docker images are cached for faster builds
- SHA256 checksums provided for binary verification
- All containers run as non-root for security

---

🤖 Generated with Claude Code
