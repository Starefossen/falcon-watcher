package parser

import (
	"testing"
)

func TestParse(t *testing.T) {
	sampleOutput := `
=== EndpointSecurity ===

exec: 0
execStats:
    tto: 0
    eto: 
    drops: 0
authExecCount: 3260

=== kill_process ===

failure_count: 0
success_count: 5

=== StaticAnalysis ===

avg: 144050040
requests: 520
responses: 520

=== Communications ===
Event Sums                                                                         1m       5m
Events Sent                                                                        1m       5m
    ProcessRollup2MacV12                                                           39       1079
    NetworkConnectIP4MacV15                                                        9        139
`

	stats := Parse(sampleOutput)

	if stats.AuthExecCount != 3260 {
		t.Errorf("Expected AuthExecCount to be 3260, got %d", stats.AuthExecCount)
	}
	if stats.Kills != 5 {
		t.Errorf("Expected Kills to be 5, got %d", stats.Kills)
	}
	if stats.FilesScanned != 520 {
		t.Errorf("Expected FilesScanned to be 520, got %d", stats.FilesScanned)
	}
	if stats.PR2Events1m != 39 {
		t.Errorf("Expected PR2Events1m to be 39, got %d", stats.PR2Events1m)
	}
	if stats.ESDrops != 0 {
		t.Errorf("Expected ESDrops to be 0, got %d", stats.ESDrops)
	}
	if stats.NetworkConnections != 9 {
		t.Errorf("Expected NetworkConnections to be 9, got %d", stats.NetworkConnections)
	}
}

func TestParseEmpty(t *testing.T) {
	stats := Parse("")
	if stats.AuthExecCount != 0 || stats.Kills != 0 || stats.FilesScanned != 0 || stats.PR2Events1m != 0 || stats.ESDrops != 0 || stats.NetworkConnections != 0 {
		t.Errorf("Expected all stats to be 0 for empty output, got %+v", stats)
	}
}
