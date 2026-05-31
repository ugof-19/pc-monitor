module pc-monitor/backend

go 1.21

// gopsutil is kept for cross-platform system monitoring (CPU, memory, disk).
// Alternative would be platform-specific commands making the code complex.
// GPU monitoring uses nvidia-smi/rocm-smi (zero dependency).
require github.com/shirou/gopsutil/v3 v3.23.10