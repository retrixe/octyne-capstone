//go:build linux

package system

import "testing"

func TestParseMeminfoKB(t *testing.T) {
	cases := []struct {
		line string
		want uint64
	}{
		{"MemTotal:       16384000 kB", 16384000},
		{"MemAvailable:  8192000 kB", 8192000},
		{"garbage", 0},
	}
	for _, tc := range cases {
		t.Run(tc.line, func(t *testing.T) {
			if got := parseMeminfoKB(tc.line); got != tc.want {
				t.Fatalf("got %d want %d", got, tc.want)
			}
		})
	}
}

func TestGetNodeStats(t *testing.T) {
	stats, err := GetNodeStats()
	if err != nil {
		t.Fatal(err)
	}
	if stats.TotalMemory == 0 {
		t.Fatal("expected non-zero total memory on linux")
	}
}