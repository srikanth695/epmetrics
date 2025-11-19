package collector

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// CollectMetrics executes the Bash script and returns the metrics in a format suitable for Prometheus.
func CollectMetrics(scriptPath string) (string, error) {
	cmd := exec.Command("bash", scriptPath)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("failed to execute script: %v, output: %s", err, out.String())
	}

	metrics := parseMetrics(out.String())
	return metrics, nil
}

// parseMetrics processes the output of the Bash script and formats it for Prometheus.
func parseMetrics(output string) string {
	lines := strings.Split(output, "\n")
	var metricsBuilder strings.Builder

	for _, line := range lines {
		if line == "" {
			continue
		}
		metricsBuilder.WriteString(fmt.Sprintf("%s\n", line))
	}

	return metricsBuilder.String()
}