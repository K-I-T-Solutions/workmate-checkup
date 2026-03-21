//go:build windows
// +build windows

package logs

import (
	"encoding/csv"
	"os/exec"
	"strings"
	"time"
)

func fetchJournalLogs(since time.Duration) ([]Entry, error) {
	minutes := int(since.Minutes())

	// PowerShell: Get-EventLog System last N minutes
	script := `Get-EventLog -LogName System -After (Get-Date).AddMinutes(-` +
		itoa(minutes) + `) | ` +
		`Select-Object TimeGenerated,EntryType,Source,Message | ` +
		`ConvertTo-Csv -NoTypeInformation`

	cmd := exec.Command("powershell", "-NoProfile", "-Command", script)
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(string(out), "\r\n", "\n")
	r := csv.NewReader(strings.NewReader(strings.TrimSpace(normalized)))
	rows, err := r.ReadAll()
	if err != nil {
		return nil, err
	}

	var entries []Entry
	for i, row := range rows {
		if i == 0 {
			continue
		}
		if len(row) < 4 {
			continue
		}
		msg := strings.TrimSpace(row[3])
		// Only first line of message
		if idx := strings.IndexByte(msg, '\n'); idx >= 0 {
			msg = msg[:idx]
		}
		entries = append(entries, Entry{
			Timestamp: strings.TrimSpace(row[0]),
			Priority:  windowsPriority(strings.TrimSpace(row[1])),
			Unit:      strings.TrimSpace(row[2]),
			Message:   msg,
		})
	}

	return entries, nil
}

func windowsPriority(entryType string) string {
	switch strings.ToLower(entryType) {
	case "error":
		return "ERROR"
	case "warning":
		return "WARNING"
	case "information":
		return "INFO"
	case "failureaudit":
		return "CRITICAL"
	default:
		return "INFO"
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	result := ""
	for n > 0 {
		result = string(rune('0'+n%10)) + result
		n /= 10
	}
	return result
}
