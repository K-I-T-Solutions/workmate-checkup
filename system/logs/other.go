//go:build !linux
// +build !linux

// Logs Other (system/logs/other.go)
package logs

import (
	"errors"
	"time"
)

func fetchJournalLogs(since time.Duration) ([]Entry, error) {
	return nil, errors.New("systemd logs sind nur auf Linux verfügbar")
}
