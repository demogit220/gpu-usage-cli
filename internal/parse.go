package internal

import (
	"fmt"
	"strconv"
	"strings"
)

// GPUStat represents a single GPU's utilization and memory usage.
type GPUStat struct {
	Index int `json:"index"`
	Util  int `json:"util"`
	MemMB int `json:"mem_mb"`
}

// ParseNvidiaSMIOutput parses output from:
// nvidia-smi --query-gpu=utilization.gpu,memory.used --format=csv,noheader,nounits
// It accepts multiple lines (one per GPU) and returns a slice of GPUStat.
func ParseNvidiaSMIOutput(output string) ([]GPUStat, error) {
	out := strings.TrimSpace(output)
	if out == "" {
		return nil, fmt.Errorf("empty output")
	}

	lines := strings.Split(out, "\n")
	stats := make([]GPUStat, 0, len(lines))

	for idx, line := range lines {
		parts := strings.Split(line, ",")
		if len(parts) < 2 {
			return nil, fmt.Errorf("malformed line %d: %q", idx, line)
		}
		utilStr := strings.TrimSpace(parts[0])
		memStr := strings.TrimSpace(parts[1])

		util, err := strconv.Atoi(utilStr)
		if err != nil {
			return nil, fmt.Errorf("invalid utilization value on line %d: %w", idx, err)
		}
		mem, err := strconv.Atoi(memStr)
		if err != nil {
			return nil, fmt.Errorf("invalid memory value on line %d: %w", idx, err)
		}

		stats = append(stats, GPUStat{Index: idx, Util: util, MemMB: mem})
	}

	return stats, nil
}
