// system/cpu_linux.go
package system

import (
    "bufio"
    "os"
    "strconv"
    "strings"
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
        if len(fields) < 5 {
            return 0
        }

        var total uint64
        for i := 1; i < len(fields); i++ {
            v, _ := strconv.ParseUint(fields[i], 10, 64)
            total += v
        }

        // idle is field[4]
        idle, _ := strconv.ParseUint(fields[4], 10, 64)
        // For now return total - idle as percentage (simplified)
        return float64(total-idle) / float64(total) * 100
    }
    return 0
}