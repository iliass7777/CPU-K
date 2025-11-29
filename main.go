package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"runtime"
	"strings"
)

// HardwareInfo holds all the system data we want to send to the UI
type HardwareInfo struct {
	OS         string  `json:"os"`
	Kernel     string  `json:"kernel"`
	Arch       string  `json:"arch"`
	Hostname   string  `json:"hostname"`
	CPUModel   string  `json:"cpu_model"`
	CPUCores   int     `json:"cpu_cores"`
	CPUMHz     float64 `json:"cpu_mhz"`
	CPUCache   string  `json:"cpu_cache"`
	MemTotal   string  `json:"mem_total"`
	MemFree    string  `json:"mem_free"`
	DistroName string  `json:"distro_name"`
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/data", enableCORS(handleData))

	fmt.Println("---------------------------------------------")
	fmt.Println("  Linux-Z Backend Service")
	fmt.Println("  Running on: http://localhost:8080")
	fmt.Println("---------------------------------------------")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}

// Middleware to allow the React app to talk to this server
func enableCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)
	}
}

func handleData(w http.ResponseWriter, r *http.Request) {
	info := gatherSystemInfo()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(info)
}

func gatherSystemInfo() HardwareInfo {
	info := HardwareInfo{
		OS:       runtime.GOOS,
		Arch:     runtime.GOARCH,
		CPUCores: runtime.NumCPU(),
	}

	// 1. Get Hostname
	hostname, _ := os.Hostname()
	info.Hostname = hostname

	// 2. Get CPU Info from /proc/cpuinfo
	file, err := os.Open("/proc/cpuinfo")
	if err == nil {
		defer file.Close()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "model name") {
				parts := strings.Split(line, ":")
				if len(parts) > 1 {
					info.CPUModel = strings.TrimSpace(parts[1])
				}
			}
			if strings.HasPrefix(line, "cpu MHz") {
				parts := strings.Split(line, ":")
				if len(parts) > 1 {
					fmt.Sscanf(strings.TrimSpace(parts[1]), "%f", &info.CPUCHz)
				}
			}
			if strings.HasPrefix(line, "cache size") {
				parts := strings.Split(line, ":")
				if len(parts) > 1 {
					info.CPUCache = strings.TrimSpace(parts[1])
				}
			}
			// Once we have the basics from the first core, we can stop
			if info.CPUModel != "" && info.CPUCHz != 0 && info.CPUCache != "" {
				break
			}
		}
	}

	// 3. Get Memory Info from /proc/meminfo
	memFile, err := os.Open("/proc/meminfo")
	if err == nil {
		defer memFile.Close()
		scanner := bufio.NewScanner(memFile)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "MemTotal:") {
				parts := strings.Fields(line)
				if len(parts) >= 2 {
					// Convert kB to GB roughly
					val := 0.0
					fmt.Sscanf(parts[1], "%f", &val)
					info.MemTotal = fmt.Sprintf("%.2f GB", val/1024/1024)
				}
			}
			if strings.HasPrefix(line, "MemAvailable:") {
				parts := strings.Fields(line)
				if len(parts) >= 2 {
					val := 0.0
					fmt.Sscanf(parts[1], "%f", &val)
					info.MemFree = fmt.Sprintf("%.2f GB", val/1024/1024)
				}
			}
		}
	}

	// 4. Get Distro Name from /etc/os-release
	osFile, err := os.Open("/etc/os-release")
	if err == nil {
		defer osFile.Close()
		scanner := bufio.NewScanner(osFile)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "PRETTY_NAME=") {
				info.DistroName = strings.Trim(line[12:], "\"")
				break
			}
		}
	}

	// Fallback/Safety for missing kernel info
	info.Kernel = "Linux Kernel (Unknown Version)" // Getting strict kernel ver requires syscalls or uname -r exec

	return info
}
