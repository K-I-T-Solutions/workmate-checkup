// Logs Info (system/logs/logs.go)

package logs

import "time"

type Entry struct {
	Timestamp string
	Priority  string // INFO, WARNING, ERROR, CRITICAL
	Unit      string // systemd unit name
	Message   string
}

type Info struct {
	Entries []Entry
	Since   time.Time
	Count   int
}

func GetLogs(since time.Duration) (Info, error) {
	entries, err := fetchJournalLogs(since)
	if err != nil {
		return Info{}, err
	}

	return Info{
		Entries: entries,
		Since:   time.Now().Add(-since),
		Count:   len(entries),
	}, nil
}
