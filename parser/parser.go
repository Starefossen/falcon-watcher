package parser

import (
	"strconv"
	"strings"
)

type FalconStats struct {
	AuthExecCount      int
	Kills              int
	FilesScanned       int
	PR2Events1m        int
	ESDrops            int
	NetworkConnections int
}

// Parse extracts the required fields from the raw stats string
func Parse(output string) FalconStats {
	return FalconStats{
		AuthExecCount:      extractInt(output, "=== EndpointSecurity ===", "authExecCount:"),
		Kills:              extractInt(output, "=== kill_process ===", "success_count:"),
		FilesScanned:       extractInt(output, "=== StaticAnalysis ===", "requests:"),
		PR2Events1m:        extractPR2(output, "ProcessRollup2MacV12"),
		ESDrops:            sumInts(output, "=== EndpointSecurity ===", "drops:"),
		NetworkConnections: extractPR2(output, "NetworkConnectIP4MacV15"),
	}
}

func extractInt(output, section, key string) int {
	sectionIndex := strings.Index(output, section)
	if sectionIndex == -1 {
		return 0
	}

	subStr := output[sectionIndex:]
	lines := strings.Split(subStr, "\n")

	for _, line := range lines {
		if strings.HasPrefix(line, "===") && line != section {
			break
		}
		if strings.Contains(line, key) {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				val, err := strconv.Atoi(parts[1])
				if err == nil {
					return val
				}
			}
		}
	}
	return 0
}

func sumInts(output, section, key string) int {
	sectionIndex := strings.Index(output, section)
	if sectionIndex == -1 {
		return 0
	}

	subStr := output[sectionIndex:]
	lines := strings.Split(subStr, "\n")

	sum := 0
	for _, line := range lines {
		if strings.HasPrefix(line, "===") && line != section {
			break
		}
		if strings.Contains(line, key) {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				val, err := strconv.Atoi(parts[1])
				if err == nil {
					sum += val
				}
			}
		}
	}
	return sum
}

func extractPR2(output, eventName string) int {
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, eventName) {
			parts := strings.Fields(trimmed)
			if len(parts) >= 2 {
				val, err := strconv.Atoi(parts[1])
				if err == nil {
					return val
				}
			}
		}
	}
	return 0
}
