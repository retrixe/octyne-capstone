//go:build !linux

package system

// NodeStats holds aggregate stats for the Octyne host.
type NodeStats struct {
	CPUUsage    float64
	MemoryUsage uint64
	TotalMemory uint64
}

// GetNodeStats returns aggregate node statistics when supported.
func GetNodeStats() (NodeStats, error) {
	return NodeStats{TotalMemory: GetTotalSystemMemory()}, nil
}