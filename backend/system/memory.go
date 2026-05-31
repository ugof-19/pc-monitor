// system/memory.go
package system

//go:build linux
//go:build !darwin

func GetMemoryUsage() float64 {
    return getMemoryUsageLinux()
}