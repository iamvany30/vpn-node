package logger

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
	"vpn-node/database"
)

type LogEntry struct {
	Time      time.Time              `json:"time"`
	Level     string                 `json:"level"`
	Component string                 `json:"component"`
	Message   string                 `json:"message"`
	Context   map[string]interface{} `json:"context,omitempty"`
}

var (
	logFileMu sync.Mutex
	ipv4Regex = regexp.MustCompile(`\b(\d{1,3}\.\d{1,3}\.\d{1,3}\.)\d{1,3}\b`)
)

func maskIPs(input string) string {
	return ipv4Regex.ReplaceAllString(input, "${1}xxx")
}

func logEvent(level, component, msg string) {
	if database.GetSetting("log_mask_ips", "1") == "1" {
		msg = maskIPs(msg)
	}

	entry := LogEntry{
		Time:      time.Now(),
		Level:     level,
		Component: component,
		Message:   msg,
	}

	jsonBytes, err := json.Marshal(entry)
	if err == nil {
		logFileMu.Lock()
		dir := "logs"
		_ = os.MkdirAll(dir, 0755)
		filePath := filepath.Join(dir, "node.log")
		f, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err == nil {
			_, _ = f.Write(append(jsonBytes, '\n'))
			f.Close()
		}
		logFileMu.Unlock()
	}
}

func Info(comp, msg string)  { logEvent("INFO", comp, msg) }
func Warn(comp, msg string)  { logEvent("WARN", comp, msg) }
func Error(comp, msg string) { logEvent("ERROR", comp, msg) }

func ReadLocalLogs(level, component, search string, limit, offset int) ([]LogEntry, error) {
	filePath := filepath.Join("logs", "node.log")
	file, err := os.Open(filePath)
	if err != nil {
		return []LogEntry{}, nil
	}
	defer file.Close()

	var entries []LogEntry
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var entry LogEntry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err == nil {
			if level != "" && entry.Level != strings.ToUpper(level) {
				continue
			}
			if component != "" && entry.Component != component {
				continue
			}
			if search != "" && !strings.Contains(strings.ToLower(entry.Message), strings.ToLower(search)) {
				continue
			}
			entries = append(entries, entry)
		}
	}

		for i, j := 0, len(entries)-1; i < j; i, j = i+1, j-1 {
		entries[i], entries[j] = entries[j], entries[i]
	}

	if offset >= len(entries) {
		return []LogEntry{}, nil
	}
	end := offset + limit
	if end > len(entries) {
		end = len(entries)
	}
	return entries[offset:end], nil
}