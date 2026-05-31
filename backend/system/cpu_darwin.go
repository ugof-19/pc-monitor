// system/cpu_darwin.go
package system

import (
    "os/exec"
    "strconv"
    "strings"
    "sync"
)

var (
    prevUser   uint64
    prevSystem uint64
    prevTotal  uint64
    mu         sync.Mutex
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

    out, err = exec.Command("sysctl", "-n", "mach.cpu.idle").Output()
    if err != nil {
        return 0
    }
    idle, _ := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)

    // Values are in nanoseconds (user + system + idle = total ticks)
    total := user + sys + idle

    mu.Lock()
    defer mu.Unlock()

    if prevTotal == 0 {
        prevUser = uint64(user)
        prevSystem = uint64(sys)
        prevTotal = uint64(total)
        return 0 // First call, no delta available yet
    }

    deltaUser := uint64(user) - prevUser
    deltaSystem := uint64(sys) - prevSystem
    deltaTotal := uint64(total) - prevTotal

    prevUser = uint64(user)
    prevSystem = uint64(sys)
    prevTotal = uint64(total)

    if deltaTotal == 0 {
        return 0
    }

    // CPU usage = (user + system) / total * 100
    return float64(deltaUser+deltaSystem) / float64(deltaTotal) * 100
}

// Helper to get current CPU ticks for testing (exposed for tests)
func getRawCPU() (user, system, idle float64, err error) {
    out, err := exec.Command("sysctl", "-n", "mach.cpu.user").Output()
    if err != nil {
        return 0, 0, 0, err
    }
    user, _ = strconv.ParseFloat(strings.TrimSpace(string(out)), 64)

    out, err = exec.Command("sysctl", "-n", "mach.cpu.system").Output()
    if err != nil {
        return 0, 0, 0, err
    }
    system, _ = strconv.ParseFloat(strings.TrimSpace(string(out)), 64)

    out, err = exec.Command("sysctl", "-n", "mach.cpu.idle").Output()
    if err != nil {
        return 0, 0, 0, err
    }
    idle, _ = strconv.ParseFloat(strings.TrimSpace(string(out)), 64)

    return user, system, idle, nil
}