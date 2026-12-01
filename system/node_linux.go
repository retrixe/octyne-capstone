//go:build linux

package system

import (
	"os"
	"runtime"
	"strconv"
	"strings"
)

// NodeStats holds aggregate stats for the Octyne host.
type NodeStats struct {
	CPUUsage    float64
	MemoryUsage uint64
	TotalMemory uint64
}

// GetNodeStats returns approximate CPU load and memory usage for this node.
func GetNodeStats() (NodeStats, error) {
	stats := NodeStats{TotalMemory: GetTotalSystemMemory()}
	meminfo, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return stats, err
	}
	var memTotal, memAvailable uint64
	for _, line := range strings.Split(string(meminfo), "\n") {
		if strings.HasPrefix(line, "MemTotal:") {
			memTotal = parseMeminfoKB(line)
		} else if strings.HasPrefix(line, "MemAvailable:") {
			memAvailable = parseMeminfoKB(line)
		}
	}
	if memTotal > 0 && memAvailable <= memTotal {
		stats.MemoryUsage = (memTotal - memAvailable) * 1024
		stats.TotalMemory = memTotal * 1024
	}
	loadavg, err := os.ReadFile("/proc/loadavg")
	if err == nil {
		fields := strings.Fields(string(loadavg))
		if len(fields) > 0 {
			load1, err := strconv.ParseFloat(fields[0], 64)
			if err == nil && runtime.NumCPU() > 0 {
				stats.CPUUsage = (load1 / float64(runtime.NumCPU())) * 100
			}
		}
	}
	return stats, nil
}

func parseMeminfoKB(line string) uint64 {
	fields := strings.Fields(line)
	if len(fields) < 2 {
		return 0
	}
	val, _ := strconv.ParseUint(fields[1], 10, 64)
	return val
}