package worker

import (
	"encoding/json"
	"io"
	"net/http"
	"time"
	"vpn-node/database"
	"vpn-node/manager"
	"vpn-node/models"
)

func StartSyncWorker(masterURL, apiKey string) {
	ticker := time.NewTicker(10 * time.Second)
	go func() {
		for range ticker.C {
			syncData(masterURL, apiKey)
		}
	}()
}

func syncData(masterURL, apiKey string) {
	req, err := http.NewRequest("GET", masterURL+"/api/node/sync", nil)
	if err != nil {
		return
	}
	req.Header.Set("X-API-Key", apiKey)

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}

	var payload struct {
		Users    []models.User     `json:"users"`
		Settings map[string]string `json:"settings"`
	}

	if err := json.Unmarshal(body, &payload); err != nil {
		return
	}

	tx, err := database.DB.Begin()
	if err != nil {
		return
	}
	defer tx.Rollback()

	_, _ = tx.Exec("DELETE FROM users")
	for _, u := range payload.Users {
		var expiresAt *string
		if u.ExpiresAt != nil {
			formatted := u.ExpiresAt.Format("2006-01-02 15:04:05")
			expiresAt = &formatted
		}
		activeInt := 0
		if u.IsActive {
			activeInt = 1
		}

		_, _ = tx.Exec(`INSERT INTO users (id, name, is_active, vless_uuid, hysteria2_password, 
			traffic_limit_gb, traffic_used_bytes, traffic_uplink_bytes, traffic_downlink_bytes, 
			speed_limit_up_mbps, speed_limit_down_mbps, allowed_protocols, allowed_ips, traffic_reset_day, expires_at) 
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			u.ID, u.Name, activeInt, u.VlessUUID, u.Hysteria2Password,
			u.TrafficLimitGB, u.TrafficUsedBytes, u.TrafficUplinkBytes, u.TrafficDownlinkBytes,
			u.SpeedLimitUpMbps, u.SpeedLimitDownMbps, u.AllowedProtocols, u.AllowedIPs, u.TrafficResetDay, expiresAt)
	}

	for k, v := range payload.Settings {
		_, _ = tx.Exec("INSERT OR REPLACE INTO settings (key, value) VALUES (?, ?)", k, v)
	}

	if err := tx.Commit(); err == nil {
		_ = manager.ApplyConfigLocal()
	}
}