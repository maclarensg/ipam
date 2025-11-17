# Build stage
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache gcc musl-dev sqlite-dev

WORKDIR /build

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary with static linking
RUN CGO_ENABLED=1 GOOS=linux go build \
    -ldflags "-s -w -linkmode external -extldflags '-static'" \
    -a \
    -o ipam \
    .

# Runtime stage
FROM alpine:latest

# Install runtime dependencies
RUN apk add --no-cache ca-certificates tzdata

# Create non-root user
RUN addgroup -g 1000 ipam && \
    adduser -D -u 1000 -G ipam ipam

# Create data directory
RUN mkdir -p /data && chown ipam:ipam /data

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/ipam .

# Switch to non-root user
USER ipam

# Set default database path to /data
ENV IPAM_DB_PATH=/data/ipam.db

# Volume for persistent data
VOLUME ["/data"]

# Default command
ENTRYPOINT ["/app/ipam"]
CMD ["--help"]
