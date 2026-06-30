package telemetry

import (
	"fmt"
	"os"
	"strings"
	"sync"
)

var (
	GlobalCPUUsage float64
	prevCPUTotal   uint64
	prevCPUIdle    uint64
	cpuMutex       sync.Mutex
)

func UpdateCPUUsage() {
	data, err := os.ReadFile("/proc/stat")
	if err != nil {
		return
	}
	lines := strings.Split(string(data), "\n")
	if len(lines) == 0 {
		return
	}
	fields := strings.Fields(lines[0])
	if len(fields) < 5 || fields[0] != "cpu" {
		return
	}

	var user, nice, system, idle, iowait, irq, softirq, steal uint64
	_, _ = fmt.Sscanf(fields[1], "%d", &user)
	_, _ = fmt.Sscanf(fields[2], "%d", &nice)
	_, _ = fmt.Sscanf(fields[3], "%d", &system)
	_, _ = fmt.Sscanf(fields[4], "%d", &idle)
	_, _ = fmt.Sscanf(fields[5], "%d", &iowait)
	_, _ = fmt.Sscanf(fields[6], "%d", &irq)
	_, _ = fmt.Sscanf(fields[7], "%d", &softirq)
	_, _ = fmt.Sscanf(fields[8], "%d", &steal)

	total := user + nice + system + idle + iowait + irq + softirq + steal
	idleTime := idle + iowait

	cpuMutex.Lock()
	defer cpuMutex.Unlock()

	if prevCPUTotal > 0 {
		totalDiff := total - prevCPUTotal
		idleDiff := idleTime - prevCPUIdle
		if totalDiff > 0 {
			GlobalCPUUsage = float64(totalDiff-idleDiff) / float64(totalDiff) * 100
		}
	}
	prevCPUTotal = total
	prevCPUIdle = idleTime
}

func GetSystemRAM() (total, used, percent float64) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return
	}
	lines := strings.Split(string(data), "\n")
	var totalVal, availVal uint64
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		if fields[0] == "MemTotal:" {
			_, _ = fmt.Sscanf(fields[1], "%d", &totalVal)
		} else if fields[0] == "MemAvailable:" {
			_, _ = fmt.Sscanf(fields[1], "%d", &availVal)
		}
	}
	if totalVal > 0 {
		total = float64(totalVal * 1024)
		used = float64((totalVal - availVal) * 1024)
		percent = (used / total) * 100
	}
	return
}

func GetSystemUptime() float64 {
	data, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(data))
	if len(fields) > 0 {
		var uptime float64
		_, _ = fmt.Sscanf(fields[0], "%f", &uptime)
		return uptime
	}
	return 0
}