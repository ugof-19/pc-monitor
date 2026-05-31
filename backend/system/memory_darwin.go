//go:build darwin

package system

func GetMemoryUsage() float64 {
    return getMemoryUsageDarwin()
}

import (
    "os/exec"
    "strconv"
    "strings"
)

func getMemoryUsageDarwin() float64 {
    out, err := exec.Command("sysctl", "-n", "hw.memsize").Output()
    if err != nil {
        return 0
    }
    totalStr := strings.TrimSpace(string(out))
    total, err := strconv.ParseFloat(totalStr, 64)
    if err != nil {
        return 0
    }

    // Get vm_page_size
    out, err = exec.Command("sysctl", "-n", "vm.pagesize").Output()
    if err != nil {
        return 0
    }
    pagesize, _ := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)

    // Use top to get active memory
    out, err = exec.Command("top", "-l", "1", "-n", "0").Output()
    if err != nil {
        return 0
    }
    // Parse output for wired/app/active
    lines := strings.Split(string(out), "\n")
    for _, line := range lines {
        if strings.Contains(line, "Pages active") {
            parts := strings.Fields(line)
            if len(parts) >= 4 {
                active, _ := strconv.ParseFloat(parts[3], 64)
                return active * pagesize / total * 100
            }
        }
    }
    return 0
}