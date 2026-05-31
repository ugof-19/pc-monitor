// system/cpu_linux.go
package system

import (
    "bufio"
    "os"
    "strconv"
    "strings"
    "sync"
)

var (
    prevTotal uint64
    prevIdle  uint64
    mu        sync.Mutex
)

func GetCPUUsage() float64 {
    file, err := os.Open("/proc/stat")
    if err != nil {
        return 0
    }
    defer file.Close()

    scanner := bufio.NewScanner(file)
    if scanner.Scan() {
        line := scanner.Text()
        fields := strings.Fields(line)
        if len(fields) < 8 {
            return 0
        }

        var total, idle uint64
        for i := 1; i <= 7; i++ {
            v, _ := strconv.ParseUint(fields[i], 10, 64)
            total += v
        }
        idle, _ = strconv.ParseUint(fields[4], 10, 64)

        mu.Lock()
        defer mu.Unlock()

        if prevTotal == 0 {
            prevTotal = total
            prevIdle = idle
            return 0 // First call, no delta available yet
        }

        deltaTotal := total - prevTotal
        deltaIdle := idle - prevIdle

        prevTotal = total
        prevIdle = idle

        if deltaTotal == 0 {
            return 0
        }

        return float64(deltaTotal-deltaIdle) / float64(deltaTotal) * 100
    }
    return 0
}