package ipam

import (
	"testing"
)

func TestIPToInt(t *testing.T) {
	tests := []struct {
		name    string
		ip      string
		want    uint32
		wantErr bool
	}{
		{"Valid IP - 0.0.0.0", "0.0.0.0", 0, false},
		{"Valid IP - 10.0.0.0", "10.0.0.0", 167772160, false},
		{"Valid IP - 192.168.1.1", "192.168.1.1", 3232235777, false},
		{"Valid IP - 255.255.255.255", "255.255.255.255", 4294967295, false},
		{"Valid IP - 172.16.0.0", "172.16.0.0", 2886729728, false},
		{"Invalid IP - missing octet", "10.0.0", 0, true},
		{"Invalid IP - too many octets", "10.0.0.0.1", 0, true},
		{"Invalid IP - invalid chars", "10.0.0.x", 0, true},
		{"Invalid IP - out of range", "256.0.0.0", 0, true},
		{"Invalid IP - empty", "", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := IPToInt(tt.ip)
			if (err != nil) != tt.wantErr {
				t.Errorf("IPToInt() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("IPToInt() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIntToIP(t *testing.T) {
	tests := []struct {
		name string
		ip   uint32
		want string
	}{
		{"Zero", 0, "0.0.0.0"},
		{"10.0.0.0", 167772160, "10.0.0.0"},
		{"192.168.1.1", 3232235777, "192.168.1.1"},
		{"255.255.255.255", 4294967295, "255.255.255.255"},
		{"172.16.0.0", 2886729728, "172.16.0.0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IntToIP(tt.ip); got != tt.want {
				t.Errorf("IntToIP() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCalculateSubnetSize(t *testing.T) {
	tests := []struct {
		name         string
		prefixLength int
		want         uint32
		wantErr      bool
	}{
		{"/32", 32, 1, false},
		{"/31", 31, 2, false},
		{"/30", 30, 4, false},
		{"/27", 27, 32, false},
		{"/24", 24, 256, false},
		{"/20", 20, 4096, false},
		{"/16", 16, 65536, false},
		{"/8", 8, 16777216, false},
		{"/1", 1, 2147483648, false},
		{"Invalid - negative", -1, 0, true},
		{"Invalid - too large", 33, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CalculateSubnetSize(tt.prefixLength)
			if (err != nil) != tt.wantErr {
				t.Errorf("CalculateSubnetSize() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("CalculateSubnetSize() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCalculateIPRange(t *testing.T) {
	tests := []struct {
		name      string
		cidr      string
		wantStart uint32
		wantEnd   uint32
		wantErr   bool
	}{
		{
			"Valid /16",
			"10.0.0.0/16",
			167772160,      // 10.0.0.0
			167837695,      // 10.0.255.255
			false,
		},
		{
			"Valid /24",
			"192.168.1.0/24",
			3232235776,     // 192.168.1.0
			3232236031,     // 192.168.1.255
			false,
		},
		{
			"Valid /27",
			"10.0.0.0/27",
			167772160,      // 10.0.0.0
			167772191,      // 10.0.0.31
			false,
		},
		{
			"Valid /32",
			"192.168.1.1/32",
			3232235777,     // 192.168.1.1
			3232235777,     // 192.168.1.1
			false,
		},
		{
			"Invalid - not network address",
			"10.0.0.5/24",
			0,
			0,
			true,
		},
		{
			"Invalid - bad CIDR",
			"10.0.0.0",
			0,
			0,
			true,
		},
		{
			"Invalid - bad IP",
			"999.0.0.0/16",
			0,
			0,
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotStart, gotEnd, err := CalculateIPRange(tt.cidr)
			if (err != nil) != tt.wantErr {
				t.Errorf("CalculateIPRange() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if gotStart != tt.wantStart {
					t.Errorf("CalculateIPRange() start = %v (%s), want %v (%s)",
						gotStart, IntToIP(gotStart), tt.wantStart, IntToIP(tt.wantStart))
				}
				if gotEnd != tt.wantEnd {
					t.Errorf("CalculateIPRange() end = %v (%s), want %v (%s)",
						gotEnd, IntToIP(gotEnd), tt.wantEnd, IntToIP(tt.wantEnd))
				}
			}
		})
	}
}

func TestFindNextAligned(t *testing.T) {
	tests := []struct {
		name      string
		ip        uint32
		alignment uint32
		want      uint32
	}{
		{"Already aligned", 256, 256, 256},
		{"Not aligned - round up", 257, 256, 512},
		{"Alignment to 32", 100, 32, 128},
		{"Alignment to 128", 200, 128, 256},
		{"Zero alignment", 100, 0, 100},
		{"IP is 0", 0, 256, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FindNextAligned(tt.ip, tt.alignment); got != tt.want {
				t.Errorf("FindNextAligned() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsAligned(t *testing.T) {
	tests := []struct {
		name      string
		ip        uint32
		alignment uint32
		want      bool
	}{
		{"Aligned to 256", 256, 256, true},
		{"Not aligned to 256", 257, 256, false},
		{"Aligned to 32", 128, 32, true},
		{"Not aligned to 32", 100, 32, false},
		{"Zero alignment", 100, 0, true},
		{"Zero IP aligned", 0, 256, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsAligned(tt.ip, tt.alignment); got != tt.want {
				t.Errorf("IsAligned() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseCIDR(t *testing.T) {
	tests := []struct {
		name           string
		cidr           string
		wantIP         string
		wantPrefix     int
		wantErr        bool
	}{
		{"Valid /16", "10.0.0.0/16", "10.0.0.0", 16, false},
		{"Valid /24", "192.168.1.0/24", "192.168.1.0", 24, false},
		{"Valid /27", "10.0.0.32/27", "10.0.0.32", 27, false},
		{"Valid /0", "0.0.0.0/0", "0.0.0.0", 0, false},
		{"Valid /32", "192.168.1.1/32", "192.168.1.1", 32, false},
		{"Invalid - no slash", "10.0.0.0", "", 0, true},
		{"Invalid - bad IP", "999.0.0.0/16", "", 0, true},
		{"Invalid - negative prefix", "10.0.0.0/-1", "", 0, true},
		{"Invalid - prefix too large", "10.0.0.0/33", "", 0, true},
		{"Invalid - non-numeric prefix", "10.0.0.0/abc", "", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotIP, gotPrefix, err := ParseCIDR(tt.cidr)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseCIDR() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if gotIP != tt.wantIP {
					t.Errorf("ParseCIDR() IP = %v, want %v", gotIP, tt.wantIP)
				}
				if gotPrefix != tt.wantPrefix {
					t.Errorf("ParseCIDR() prefix = %v, want %v", gotPrefix, tt.wantPrefix)
				}
			}
		})
	}
}

func TestValidateCIDR(t *testing.T) {
	tests := []struct {
		name    string
		cidr    string
		wantErr bool
	}{
		{"Valid /16", "10.0.0.0/16", false},
		{"Valid /24", "192.168.1.0/24", false},
		{"Invalid - not network address", "10.0.0.5/24", true},
		{"Invalid - bad format", "10.0.0.0", true},
		{"Invalid - bad IP", "999.0.0.0/16", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateCIDR(tt.cidr)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateCIDR() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// Benchmark tests
func BenchmarkIPToInt(b *testing.B) {
	for i := 0; i < b.N; i++ {
		IPToInt("192.168.1.1")
	}
}

func BenchmarkIntToIP(b *testing.B) {
	for i := 0; i < b.N; i++ {
		IntToIP(3232235777)
	}
}

func BenchmarkCalculateSubnetSize(b *testing.B) {
	for i := 0; i < b.N; i++ {
		CalculateSubnetSize(24)
	}
}

func BenchmarkFindNextAligned(b *testing.B) {
	for i := 0; i < b.N; i++ {
		FindNextAligned(12345, 256)
	}
}
