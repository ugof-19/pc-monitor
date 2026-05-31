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

type Collector struct {
	mu              sync.RWMutex
	currentStatus   SystemStatus
	ticker          *time.Ticker
	stop            chan struct{}
	restart         chan struct{}
	refreshInterval int
}

var collector *Collector

func init() {
	collector = NewCollector(10) // default 10 seconds
}

// NewCollector creates a new Collector with the specified refresh interval.
func NewCollector(refreshInterval int) *Collector {
	c := &Collector{
		refreshInterval: refreshInterval,
		stop:            make(chan struct{}),
		restart:         make(chan struct{}),
	}
	c.ticker = time.NewTicker(time.Duration(refreshInterval) * time.Second)
	go c.run()
	return c
}

func (c *Collector) run() {
	for {
		select {
		case <-c.ticker.C:
			c.collect()
		case <-c.restart:
			c.ticker.Stop()
			c.ticker = time.NewTicker(time.Duration(c.getInterval()) * time.Second)
		case <-c.stop:
			c.ticker.Stop()
			return
		}
	}
}

func (c *Collector) collect() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.currentStatus.CPU = system.GetCPUUsage()
	c.currentStatus.Memory = system.GetMemoryUsage()
	c.currentStatus.GPU = system.GetGPUUsage()
	c.currentStatus.Disk = system.GetDiskUsage()
}

// Restart restarts the collector with the current configured interval.
func (c *Collector) Restart() {
	select {
	case c.restart <- struct{}{}:
	default:
	}
}

func (c *Collector) getInterval() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.refreshInterval
}

func (c *Collector) setInterval(interval int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.refreshInterval = interval
}

// StartCollector starts the global collector (for backwards compatibility).
func StartCollector() {
	// Collector is already started in init()
}

// GetStatus returns the current system status.
func (c *Collector) GetStatus() SystemStatus {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.currentStatus
}

func HandleStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(collector.GetStatus())
}

func HandleConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(Config{RefreshInterval: collector.getInterval()})
		return
	}
	if r.Method == http.MethodPost {
		var newConfig Config
		if err := json.NewDecoder(r.Body).Decode(&newConfig); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		collector.setInterval(newConfig.RefreshInterval)
		collector.Restart()
		fmt.Fprintf(w, "OK")
		return
	}
	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func HandleHealth(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "OK")
}