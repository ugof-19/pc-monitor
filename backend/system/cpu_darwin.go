// system/cpu_darwin.go
package system

import (
    "os/exec"
    "strconv"
    "strings"
)

func GetCPUUsage() float64 {
    out, err := exec.Command("sysctl", "-n", "mach.cpu.user").Output()
    if err != nil {
        return 0
    }
    user, _ := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)

    out, err = exec.Command("sysctl", "-n", "mach.cpu.system").Output()
    if err != nil {
        return 0
    }
    sys, _ := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)

    return user + sys
}