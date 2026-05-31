package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/disk"
)

type SystemStats struct {
	CPU    CPUStats    `json:"cpu"`
	Memory MemoryStats `json:"memory"`
	Disk   DiskStats   `json:"disk"`
}

type CPUStats struct {
	Percent float64 `json:"percent"`
	Cores   int     `json:"cores"`
}

type MemoryStats struct {
	Percent   float64 `json:"percent"`
	UsedGB    float64 `json:"used_gb"`
	TotalGB   float64 `json:"total_gb"`
}

type DiskStats struct {
	Percent   float64 `json:"percent"`
	UsedGB    float64 `json:"used_gb"`
	TotalGB   float64 `json:"total_gb"`
}

func getCPUStats() (CPUStats, error) {
	percent, err := cpu.Percent(time.Second, false)
	if err != nil {
		return CPUStats{}, err
	}
	count, err := cpu.Counts(true)
	if err != nil {
		return CPUStats{}, err
	}
	return CPUStats{
		Percent: percent[0],
		Cores:   count,
	}, nil
}

func getMemoryStats() (MemoryStats, error) {
	v, err := mem.VirtualMemory()
	if err != nil {
		return MemoryStats{}, err
	}
	return MemoryStats{
		Percent: v.UsedPercent,
		UsedGB:  float64(v.Used) / (1024 * 1024 * 1024),
		TotalGB: float64(v.Total) / (1024 * 1024 * 1024),
	}, nil
}

func getDiskStats() (DiskStats, error) {
	parts, err := disk.Partitions(false)
	if err != nil {
		return DiskStats{}, err
	}
	if len(parts) == 0 {
		return DiskStats{}, nil
	}
	usage, err := disk.Usage(parts[0].Mountpoint)
	if err != nil {
		return DiskStats{}, err
	}
	return DiskStats{
		Percent:   usage.UsedPercent,
		UsedGB:    float64(usage.Used) / (1024 * 1024 * 1024),
		TotalGB:   float64(usage.Total) / (1024 * 1024 * 1024),
	}, nil
}

func statsHandler(w http.ResponseWriter, r *http.Request) {
	cpuStats, err := getCPUStats()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	memStats, err := getMemoryStats()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	diskStats, err := getDiskStats()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	stats := SystemStats{
		CPU:    cpuStats,
		Memory: memStats,
		Disk:   diskStats,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func main() {
	http.HandleFunc("/stats", statsHandler)
	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}