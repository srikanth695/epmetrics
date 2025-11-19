package collector

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// CollectMetrics executes the bash script and parses its output into Prometheus-compatible metrics.
func CollectMetrics(scriptPath string) (map[string]float64, error) {
	cmd := exec.Command(scriptPath)
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	if err != nil {
		return nil, fmt.Errorf("failed to execute script: %w", err)
	}

	return parseMetrics(out.String()), nil
}

// parseMetrics converts the output of the bash script into a map of metrics.
func parseMetrics(output string) map[string]float64 {
	metrics := make(map[string]float64)
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) != 2 {
			continue
		}
		name := parts[0]
		value, err := parseValue(parts[1])
		if err == nil {
			metrics[name] = value
		}
	}

	return metrics
}

// parseValue converts a string value to a float64.
func parseValue(value string) (float64, error) {
	return strconv.ParseFloat(value, 64)
}