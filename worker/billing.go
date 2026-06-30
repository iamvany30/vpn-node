package worker

import (
	"time"
	"vpn-node/database"
	"vpn-node/manager"
)

func StartLocalBillingWorker() {
	ticker := time.NewTicker(30 * time.Second)
	go func() {
		for range ticker.C {
			query := `
			UPDATE users SET is_active = 0 
			WHERE is_active = 1 
			AND (
				(expires_at < datetime('now', 'localtime')) 
				OR 
				(traffic_limit_gb > 0 AND traffic_used_bytes >= (traffic_limit_gb * 1073741824))
			);`

			res, err := database.DB.Exec(query)
			if err != nil {
				continue
			}
			affected, _ := res.RowsAffected()
			if affected > 0 {
				_ = manager.ApplyConfigLocal()
			}
		}
	}()
}