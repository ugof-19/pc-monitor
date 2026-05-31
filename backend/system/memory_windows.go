//go:build windows

package system

func GetMemoryUsage() float64 {
    return getMemoryUsageWindows()
}

import (
    "os/exec"
    "strconv"
    "strings"
)

func getMemoryUsageWindows() float64 {
    out, err := exec.Command("wmic", "OS", "get", "FreePhysicalMemory,TotalVisibleMemorySize").Output()
    if err != nil {
        return 0
    }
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
    return 0
}