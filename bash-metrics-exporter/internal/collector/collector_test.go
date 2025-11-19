package collector

import (
	"testing"
	"os/exec"
	"strings"
)

func TestCollectMetrics(t *testing.T) {
	output, err := exec.Command("/path/to/your/scripts/collect.sh").Output()
	if err != nil {
		t.Fatalf("Failed to execute script: %v", err)
	}

	metrics := string(output)
	if !strings.Contains(metrics, "desired_metric_name") {
		t.Errorf("Expected metrics output to contain 'desired_metric_name', got: %s", metrics)
	}
}