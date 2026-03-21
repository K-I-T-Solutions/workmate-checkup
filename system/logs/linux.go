//go:build linux
// +build linux

// Logs Linux (system/logs/linux.go)
package logs

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

type journalEntry struct {
	Timestamp       string `json:"__REALTIME_TIMESTAMP"`
	Priority        string `json:"PRIORITY"`
	SyslogID        string `json:"SYSLOG_IDENTIFIER"`
	SystemdUnit     string `json:"_SYSTEMD_UNIT"`
	Message         string `json:"MESSAGE"`
	BootID          string `json:"_BOOT_ID"`
}

func fetchJournalLogs(since time.Duration) ([]Entry, error) {
	// Format duration for journalctl (e.g., "30 minutes ago")
	sinceStr := formatDuration(since)

	// journalctl --output=json --since="30 minutes ago" --no-pager
	cmd := exec.Command("journalctl", "--output=json", "--since="+sinceStr, "--no-pager")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}

	if err := cmd.Start(); err != nil {
		return nil, err
	}

	var entries []Entry
	scanner := bufio.NewScanner(stdout)

	for scanner.Scan() {
		line := scanner.Text()
		var jEntry journalEntry

		if err := json.Unmarshal([]byte(line), &jEntry); err != nil {
			// Skip malformed JSON lines
			continue
		}

		// Convert to our Entry format — keep only first line of message
		msg := jEntry.Message
		if idx := strings.IndexByte(msg, '\n'); idx >= 0 {
			msg = msg[:idx]
		}
		entry := Entry{
			Timestamp: formatTimestamp(jEntry.Timestamp),
			Priority:  formatPriority(jEntry.Priority),
			Unit:      jEntry.SystemdUnit,
			Message:   msg,
		}

		// Use SYSLOG_IDENTIFIER if _SYSTEMD_UNIT is empty
		if entry.Unit == "" {
			entry.Unit = jEntry.SyslogID
		}

		entries = append(entries, entry)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	if err := cmd.Wait(); err != nil {
		// journalctl might return error if no logs found - that's ok
		// Return what we have
	}

	return entries, nil
}

func formatDuration(d time.Duration) string {
	// Convert duration to human-readable format for journalctl
	minutes := int(d.Minutes())
	hours := int(d.Hours())

	if hours > 0 {
		return fmt.Sprintf("%d hours ago", hours)
	}
	return fmt.Sprintf("%d minutes ago", minutes)
}

func formatTimestamp(ts string) string {
	// Timestamp is in microseconds since epoch
	if ts == "" {
		return "N/A"
	}

	// Convert to Unix timestamp (seconds)
	var microseconds int64
	fmt.Sscanf(ts, "%d", &microseconds)
	seconds := microseconds / 1000000

	t := time.Unix(seconds, 0)
	return t.Format("2006-01-02 15:04:05")
}

func formatPriority(priority string) string {
	// Syslog priority levels:
	// 0=emerg, 1=alert, 2=crit, 3=err, 4=warning, 5=notice, 6=info, 7=debug
	switch priority {
	case "0", "1", "2":
		return "CRITICAL"
	case "3":
		return "ERROR"
	case "4":
		return "WARNING"
	case "5", "6":
		return "INFO"
	case "7":
		return "DEBUG"
	default:
		return "UNKNOWN"
	}
}
