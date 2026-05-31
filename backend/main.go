package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
)

// Flat response format as per spec
type StatusResponse struct {
	CPU       float64 `json:"cpu"`
	Memory    float64 `json:"memory"`
	GPU       float64 `json:"gpu"`
	Disk      float64 `json:"disk"`
	Timestamp int64   `json:"timestamp"`
}

func getCPUPercent() (float64, error) {
	percent, err := cpu.Percent(time.Second, false)
	if err != nil {
		return 0, err
	}
	return percent[0], nil
}

func getMemoryPercent() (float64, error) {
	v, err := mem.VirtualMemory()
	if err != nil {
		return 0, err
	}
	return v.UsedPercent, nil
}

func getDiskPercent() (float64, error) {
	parts, err := disk.Partitions(false)
	if err != nil {
		return 0, err
	}
	if len(parts) == 0 {
		return 0, nil
	}
	usage, err := disk.Usage(parts[0].Mountpoint)
	if err != nil {
		return 0, err
	}
	return usage.UsedPercent, nil
}

func getGPUPercent() (float64, error) {
	// Try nvidia-smi first
	cmd := exec.Command("nvidia-smi", "--query-gpu=utilization.gpu", "--format=csv,noheader,nounits")
	output, err := cmd.Output()
	if err != nil {
		// Try rocm-smi for AMD GPUs
		cmd = exec.Command("rocm-smi", "--query-gpu=utilization.gpu", "--format=csv,noheader,nounits")
		output, err = cmd.Output()
		if err != nil {
			return 0, nil // GPU monitoring not available
		}
	}

	gpuStr := strings.TrimSpace(string(output))
	gpuPercent, err := strconv.ParseFloat(gpuStr, 64)
	if err != nil {
		return 0, nil
	}
	return gpuPercent, nil
}

func statusHandler(w http.ResponseWriter, r *http.Request) {
	cpu, err := getCPUPercent()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	memory, err := getMemoryPercent()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	disk, err := getDiskPercent()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	gpu, err := getGPUPercent()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := StatusResponse{
		CPU:       cpu,
		Memory:    memory,
		GPU:       gpu,
		Disk:      disk,
		Timestamp: time.Now().Unix(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "OK")
}

func main() {
	http.HandleFunc("/api/status", statusHandler)
	http.HandleFunc("/health", healthHandler)
	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}