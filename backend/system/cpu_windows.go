// system/cpu_windows.go
package system

import (
    "os/exec"
    "strconv"
    "strings"
)

func GetCPUUsage() float64 {
    out, err := exec.Command("wmic", "cpu", "get", "loadpercentage").Output()
    if err != nil {
        return 0
    }
    lines := strings.Split(string(out), "\n")
    if len(lines) >= 2 {
        val := strings.TrimSpace(lines[1])
        f, err := strconv.ParseFloat(val, 64)
        if err == nil {
            return f
        }
    }
    return 0
}