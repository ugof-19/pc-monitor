package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"pcm/system"
)

type SystemStatus struct {
	CPU    float64 `json:"cpu"`
	Memory float64 `json:"memory"`
	GPU    float64 `json:"gpu"`
	Disk   float64 `json:"disk"`
}

type Config struct {
	RefreshInterval int `json:"refreshInterval"`
}

var (
	currentStatus SystemStatus
	config        Config
	mu            sync.RWMutex
)

func init() {
	config.RefreshInterval = 10 // seconds
}

func StartCollector() {
	ticker := time.NewTicker(time.Duration(config.RefreshInterval) * time.Second)
	go func() {
		for range ticker.C {
			mu.Lock()
			currentStatus.CPU = system.GetCPUUsage()
			currentStatus.Memory = system.GetMemoryUsage()
			currentStatus.GPU = system.GetGPUUsage()
			currentStatus.Disk = system.GetDiskUsage()
			mu.Unlock()
		}
	}()
}

func HandleStatus(w http.ResponseWriter, r *http.Request) {
	mu.RLock()
	defer mu.RUnlock()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(currentStatus)
}

func HandleConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(config)
		return
	}
	if r.Method == http.MethodPost {
		var newConfig Config
		if err := json.NewDecoder(r.Body).Decode(&newConfig); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		mu.Lock()
		config = newConfig
		mu.Unlock()
		fmt.Fprintf(w, "OK")
		return
	}
	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func HandleHealth(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "OK")
}