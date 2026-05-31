//go:build linux

package system

func GetMemoryUsage() float64 {
    return getMemoryUsageLinux()
}

import (
    "bufio"
    "os"
    "strconv"
)

func getMemoryUsageLinux() float64 {
    file, err := os.Open("/proc/meminfo")
    if err != nil {
        return 0
    }
    defer file.Close()

    var total, available uint64
    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        line := scanner.Text()
        var name string
        var value uint64
        fields, err := parseMeminfoLine(line)
        if err != nil {
            continue
        }
        name = fields[0]
        value, _ = strconv.ParseUint(fields[1], 10, 64)

        if name == "MemTotal:" {
            total = value * 1024 // KB to bytes
        }
        if name == "MemAvailable:" {
            available = value * 1024
        }
    }

    if total == 0 {
        return 0
    }
    used := total - available
    return float64(used) / float64(total) * 100
}

func parseMeminfoLine(line string) ([]string, error) {
    // Simplified parser for /proc/meminfo lines
    parts := make([]string, 0, 2)
    i := 0
    start := 0
    for i <= len(line) {
        if i == len(line) || line[i] == ' ' || line[i] == ':' {
            if start < i {
                parts = append(parts, line[start:i])
            }
            start = i + 1
            if line[i] == ':' {
                break
            }
        }
        i++
    }
    return parts, nil
}