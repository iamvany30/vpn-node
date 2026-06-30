package telemetry

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"
	"vpn-node/database"

	statsService "github.com/v2fly/v2ray-core/v5/app/stats/command"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type NodeStat struct {
	Username  string `json:"username"`
	Bytes     int64  `json:"bytes"`
	Direction string `json:"direction"`
}

func StartTelemetryWorker(masterURL, apiKey string) {
	ticker := time.NewTicker(5 * time.Second)
	go func() {
		for range ticker.C {
			UpdateCPUUsage()
			collectTrafficAndPush(masterURL, apiKey)
			pushSysStatsToMaster(masterURL, apiKey) 		}
	}()
}

func collectTrafficAndPush(masterURL, apiKey string) {
	conn, err := grpc.Dial("127.0.0.1:10085", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return
	}
	defer conn.Close()

	client := statsService.NewStatsServiceClient(conn)
	resp, err := client.QueryStats(context.Background(), &statsService.QueryStatsRequest{
		Pattern: "user>>>",
		Reset_:  true,
	})
	if err != nil {
		return
	}

	var stats []NodeStat
	for _, stat := range resp.Stat {
		parts := strings.Split(stat.Name, ">>>")
		if len(parts) == 4 && parts[0] == "user" && parts[2] == "traffic" {
			username := parts[1]
			bytesVal := stat.Value
			direction := parts[3]

			if bytesVal > 0 {
				stats = append(stats, NodeStat{
					Username:  username,
					Bytes:     bytesVal,
					Direction: direction,
				})
				
				_, _ = database.DB.Exec("INSERT INTO pending_stats (username, bytes, direction) VALUES (?, ?, ?)", username, bytesVal, direction)
			}
		}
	}

	flushStatsToMaster(masterURL, apiKey)
}

func flushStatsToMaster(masterURL, apiKey string) {
	rows, err := database.DB.Query("SELECT id, username, bytes, direction FROM pending_stats")
	if err != nil {
		return
	}
	defer rows.Close()

	var list []NodeStat
	var ids []int64
	for rows.Next() {
		var id int64
		var stat NodeStat
		if err := rows.Scan(&id, &stat.Username, &stat.Bytes, &stat.Direction); err == nil {
			list = append(list, stat)
			ids = append(ids, id)
		}
	}

	if len(list) == 0 {
		return
	}

	body, _ := json.Marshal(list)
	req, err := http.NewRequest("POST", masterURL+"/api/node/stats", bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("X-API-Key", apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err == nil {
		_ = resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			for _, id := range ids {
				_, _ = database.DB.Exec("DELETE FROM pending_stats WHERE id = ?", id)
			}
		}
	}
}

func pushSysStatsToMaster(masterURL, apiKey string) {
	totalRAM, usedRAM, ramPercent := GetSystemRAM()
	uptime := GetSystemUptime()

	payload := map[string]interface{}{
		"cpu_usage":       GlobalCPUUsage,
		"ram_total_bytes": totalRAM,
		"ram_used_bytes":  usedRAM,
		"ram_percent":     ramPercent,
		"uptime_seconds":  uptime,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return
	}

	req, err := http.NewRequest("POST", masterURL+"/api/node/sysstats", bytes.NewReader(body))
	if err != nil {
		return
	}

	nodeID := os.Getenv("NODE_ID")
	if nodeID == "" {
		nodeID, _ = os.Hostname()
	}

	req.Header.Set("X-API-Key", apiKey)
	req.Header.Set("X-Node-ID", nodeID)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err == nil {
		_ = resp.Body.Close()
	}
}