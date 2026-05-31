// system/cpu.go
package system

//go:build linux
//go:build !darwin

func GetCPUUsage() float64 {
    return getCPUUsageLinux()
}