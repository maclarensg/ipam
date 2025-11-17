package ipam

import (
	"fmt"
	"net"
	"strings"
)

// IPToInt converts an IP address string to a 32-bit unsigned integer
func IPToInt(ipStr string) (uint32, error) {
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return 0, fmt.Errorf("invalid IP address: %s", ipStr)
	}

	// Convert to IPv4
	ip = ip.To4()
	if ip == nil {
		return 0, fmt.Errorf("not a valid IPv4 address: %s", ipStr)
	}

	// Convert bytes to uint32
	return uint32(ip[0])<<24 | uint32(ip[1])<<16 | uint32(ip[2])<<8 | uint32(ip[3]), nil
}

// IntToIP converts a 32-bit unsigned integer to an IP address string
func IntToIP(ipInt uint32) string {
	return fmt.Sprintf("%d.%d.%d.%d",
		(ipInt>>24)&0xFF,
		(ipInt>>16)&0xFF,
		(ipInt>>8)&0xFF,
		ipInt&0xFF)
}

// CalculateSubnetSize calculates the number of IP addresses for a given prefix length
func CalculateSubnetSize(prefixLength int) (uint32, error) {
	if prefixLength < 0 || prefixLength > 32 {
		return 0, fmt.Errorf("prefix length must be between 0 and 32, got %d", prefixLength)
	}
	return 1 << (32 - prefixLength), nil
}

// CalculateIPRange calculates the start and end IP addresses from a CIDR notation
func CalculateIPRange(cidr string) (start uint32, end uint32, err error) {
	ip, ipNet, err := net.ParseCIDR(cidr)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid CIDR notation: %s", cidr)
	}

	// Get the network address (start IP)
	start, err = IPToInt(ipNet.IP.String())
	if err != nil {
		return 0, 0, err
	}

	// Calculate the size of the subnet
	ones, bits := ipNet.Mask.Size()
	if bits != 32 {
		return 0, 0, fmt.Errorf("not an IPv4 CIDR: %s", cidr)
	}

	size, err := CalculateSubnetSize(ones)
	if err != nil {
		return 0, 0, err
	}

	// End IP is start + size - 1
	end = start + size - 1

	// Verify the provided IP is the network address
	providedIP, _ := IPToInt(ip.String())
	if providedIP != start {
		return 0, 0, fmt.Errorf("IP %s is not the network address for CIDR %s (should be %s)",
			ip.String(), cidr, IntToIP(start))
	}

	return start, end, nil
}

// FindNextAligned finds the next IP address that is aligned to the given boundary
func FindNextAligned(ip uint32, alignment uint32) uint32 {
	if alignment == 0 {
		return ip
	}
	// Formula: ((ip + alignment - 1) / alignment) * alignment
	return ((ip + alignment - 1) / alignment) * alignment
}

// IsAligned checks if an IP address is aligned to the given boundary
func IsAligned(ip uint32, alignment uint32) bool {
	if alignment == 0 {
		return true
	}
	return ip%alignment == 0
}

// ParseCIDR parses a CIDR string and returns the IP and prefix length
func ParseCIDR(cidr string) (ip string, prefixLength int, err error) {
	parts := strings.Split(cidr, "/")
	if len(parts) != 2 {
		return "", 0, fmt.Errorf("invalid CIDR format: %s (expected format: x.x.x.x/y)", cidr)
	}

	// Validate IP
	parsedIP := net.ParseIP(parts[0])
	if parsedIP == nil {
		return "", 0, fmt.Errorf("invalid IP address in CIDR: %s", parts[0])
	}

	// Validate prefix length
	_, err = fmt.Sscanf(parts[1], "%d", &prefixLength)
	if err != nil {
		return "", 0, fmt.Errorf("invalid prefix length in CIDR: %s", parts[1])
	}

	if prefixLength < 0 || prefixLength > 32 {
		return "", 0, fmt.Errorf("prefix length must be between 0 and 32, got %d", prefixLength)
	}

	return parts[0], prefixLength, nil
}

// ValidateCIDR validates a CIDR notation and ensures the IP is the network address
func ValidateCIDR(cidr string) error {
	_, _, err := CalculateIPRange(cidr)
	return err
}
