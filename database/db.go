package database

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func InitDB(filepath string) error {
	var err error
	DB, err = sql.Open("sqlite", filepath)
	if err != nil {
		return fmt.Errorf("ошибка открытия локальной БД узла: %v", err)
	}

		userTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY,
		name TEXT NOT NULL UNIQUE,
		is_active INTEGER NOT NULL DEFAULT 1,
		vless_uuid TEXT NOT NULL,
		hysteria2_password TEXT NOT NULL,
		traffic_limit_gb REAL DEFAULT 0,
		traffic_used_bytes INTEGER DEFAULT 0,
		traffic_uplink_bytes INTEGER DEFAULT 0,
		traffic_downlink_bytes INTEGER DEFAULT 0,
		speed_limit_up_mbps INTEGER DEFAULT 0,
		speed_limit_down_mbps INTEGER DEFAULT 0,
		allowed_protocols TEXT DEFAULT 'vless,hysteria2,tuic,naive',
		allowed_ips INTEGER DEFAULT 0,
		traffic_reset_day INTEGER DEFAULT 0,
		expires_at DATETIME
	);`

	if _, err = DB.Exec(userTable); err != nil {
		return err
	}

		settingsTable := `
	CREATE TABLE IF NOT EXISTS settings (
		key TEXT PRIMARY KEY,
		value TEXT NOT NULL
	);`

	if _, err = DB.Exec(settingsTable); err != nil {
		return err
	}

		pendingStats := `
	CREATE TABLE IF NOT EXISTS pending_stats (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL,
		bytes INTEGER NOT NULL,
		direction TEXT NOT NULL
	);`

	_, err = DB.Exec(pendingStats)
	return err
}

func GetSetting(key, fallback string) string {
	if DB == nil {
		return fallback
	}
	var value string
	err := DB.QueryRow("SELECT value FROM settings WHERE key = ?", key).Scan(&value)
	if err != nil {
		return fallback
	}
	return value
}