package manager

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

var (
	singboxCmd   *exec.Cmd
	cmdMutex     sync.Mutex
	userIPs      = make(map[string]map[string]time.Time)
	userIPsMutex sync.Mutex
)

func RecordUserIP(username, ip string) {
	userIPsMutex.Lock()
	defer userIPsMutex.Unlock()
	if _, exists := userIPs[username]; !exists {
		userIPs[username] = make(map[string]time.Time)
	}
	userIPs[username][ip] = time.Now()
}

func GetUserActiveIPs(username string) []string {
	userIPsMutex.Lock()
	defer userIPsMutex.Unlock()
	var ips []string
	now := time.Now()
	if ipMap, exists := userIPs[username]; exists {
		for ip, lastSeen := range ipMap {
			if now.Sub(lastSeen) < 5*time.Minute {
				ips = append(ips, ip)
			} else {
				delete(ipMap, ip)
			}
		}
	}
	return ips
}

func ApplyConfigLocal() error {
	cmdMutex.Lock()
	defer cmdMutex.Unlock()

	configData, err := GenerateConfigJSON()
	if err != nil {
		return err
	}

		checkCmd := exec.Command("./sing-box", "check", "-c", "stdin")
	checkCmd.Stdin = bytes.NewReader(configData)
	if err := checkCmd.Run(); err != nil {
		return fmt.Errorf("конфигурация отклонена ядром: %v", err)
	}

	_ = os.WriteFile("server.json", configData, 0644)

		if _, err := os.Stat("/run/systemd/system"); err == nil {
		_ = exec.Command("systemctl", "restart", "sing-box").Run()
		return nil
	}

	if singboxCmd != nil && singboxCmd.Process != nil {
		_ = singboxCmd.Process.Kill()
		_ = singboxCmd.Wait()
	}

	singboxCmd = exec.Command("./sing-box", "run", "-c", "server.json")
	singboxCmd.Stdout = os.Stdout
	singboxCmd.Stderr = os.Stderr
	return singboxCmd.Start()
}

func IsSingBoxRunning() string {
	cmd := exec.Command("systemctl", "is-active", "sing-box")
	output, err := cmd.Output()
	if err == nil && strings.TrimSpace(string(output)) == "active" {
		return "online"
	}
	if singboxCmd != nil && singboxCmd.Process != nil && singboxCmd.ProcessState == nil {
		return "online"
	}
	return "offline"
}