// system/gpu.go
package system

import (
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

func GetGPUUsage() float64 {
	// Try NVIDIA first
	out, err := exec.Command("nvidia-smi", "--query-gpu=utilization.gpu", "--format=csv,noheader,nounits").Output()
	if err == nil {
		val := strings.TrimSpace(string(out))
		f, err := strconv.ParseFloat(val, 64)
		if err == nil {
			return f
		}
	}

	// Try AMD (Linux)
	out, err = exec.Command("rocm-smi", "--showutilization").Output()
	if err == nil {
		// Parse ROCm output
		lines := strings.Split(string(out), "\n")
		for _, line := range lines {
			if strings.Contains(line, "GPU") && strings.Contains(line, "%") {
				re := regexp.MustCompile(`(\d+)%`)
				matches := re.FindStringSubmatch(line)
				if len(matches) >= 2 {
					f, _ := strconv.ParseFloat(matches[1], 64)
					return f
				}
			}
		}
	}

	// Try Intel (Linux)
	out, err = exec.Command("cat", "/sys/class/drm/card0/device/gpu_busy_percent").Output()
	if err == nil {
		val := strings.TrimSpace(string(out))
		f, err := strconv.ParseFloat(val, 64)
		if err == nil {
			return f
		}
	}

	return 0 // No GPU or unavailable
}