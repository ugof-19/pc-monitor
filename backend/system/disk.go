// system/disk.go
package system

import (
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

func GetDiskUsage() float64 {
	// Linux: df -h
	out, err := exec.Command("df", "-h", "/").Output()
	if err == nil {
		lines := strings.Split(string(out), "\n")
		if len(lines) >= 2 {
			fields := strings.Fields(lines[1])
			if len(fields) >= 5 {
				useStr := strings.ReplaceAll(fields[4], "%", "")
				f, err := strconv.ParseFloat(useStr, 64)
				if err == nil {
					return f
				}
			}
		}
	}

	// Darwin: df -h
	out, err = exec.Command("df", "-h", "/").Output()
	if err == nil {
		lines := strings.Split(string(out), "\n")
		if len(lines) >= 2 {
			fields := strings.Fields(lines[1])
			if len(fields) >= 5 {
				capStr := fields[4]
				re := regexp.MustCompile(`(\d+)%`)
				matches := re.FindStringSubmatch(capStr)
				if len(matches) >= 2 {
					f, _ := strconv.ParseFloat(matches[1], 64)
					return f
				}
			}
		}
	}

	// Windows: wmic
	out, err = exec.Command("wmic", "logicaldisk", "where", "DeviceID='C:'", "get", "FreeSpace,Size").Output()
	if err == nil {
		lines := strings.Split(string(out), "\n")
		if len(lines) >= 2 {
			fields := strings.Fields(lines[1])
			if len(fields) >= 2 {
				free, _ := strconv.ParseFloat(fields[0], 64)
				total, _ := strconv.ParseFloat(fields[1], 64)
				if total > 0 {
					return (1 - free/total) * 100
				}
			}
		}
	}

	return 0
}