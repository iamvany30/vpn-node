package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
	"vpn-node/database"
	"vpn-node/logger"
	"vpn-node/manager"
	"vpn-node/telemetry"
	"vpn-node/worker"

	"github.com/gin-gonic/gin"
)

func main() {
	masterURL := os.Getenv("MASTER_URL")
	apiKey := os.Getenv("API_KEY")
	port := os.Getenv("NODE_PORT")
	if port == "" {
		port = "8085"
	}

	if masterURL == "" || apiKey == "" {
		log.Fatal("ОШИБКА: Задайте переменные окружения MASTER_URL и API_KEY")
	}

		if err := database.InitDB("node.db"); err != nil {
		log.Fatalf("Ошибка локальной БД: %v", err)
	}

		telemetry.StartTelemetryWorker(masterURL, apiKey)
	worker.StartSyncWorker(masterURL, apiKey)
	worker.StartLocalBillingWorker()

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()

		auth := func(c *gin.Context) {
		key := c.GetHeader("X-API-Key")
		if key == "" {
			key = c.Query("X-API-Key")
		}
		if key != apiKey {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}
		c.Next()
	}

	r.GET("/api/node/status", auth, func(c *gin.Context) {
		totalRAM, usedRAM, ramPercent := telemetry.GetSystemRAM()
		c.JSON(http.StatusOK, gin.H{
			"status":          "online",
			"cpu_usage":       telemetry.GlobalCPUUsage,
			"ram_total_bytes": totalRAM,
			"ram_used_bytes":  usedRAM,
			"ram_percent":     ramPercent,
			"uptime_seconds":  telemetry.GetSystemUptime(),
			"sing_box":        manager.IsSingBoxRunning(),
		})
	})

	r.GET("/api/node/logs", auth, func(c *gin.Context) {
		level := c.Query("level")
		comp := c.Query("component")
		search := c.Query("search")
		
		entries, err := logger.ReadLocalLogs(level, comp, search, 100, 0)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, entries)
	})

		r.GET("/api/stream/logs", auth, func(c *gin.Context) {
		c.Writer.Header().Set("Content-Type", "text/event-stream")
		c.Writer.Header().Set("Cache-Control", "no-cache")
		c.Writer.Header().Set("Connection", "keep-alive")
		
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-c.Request.Context().Done():
				return
			case <-ticker.C:
								_, _ = fmt.Fprintf(c.Writer, ": ping\n\n")
				c.Writer.Flush()
			}
		}
	})

	fmt.Printf("🛰️  Успешный запуск узла на порту %s...\n", port)
	_ = r.Run("0.0.0.0:" + port)
}