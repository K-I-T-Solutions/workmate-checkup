// Report Writer (system/report/writer.go)

package report

import (
	"fmt"
	"os"
	"path/filepath"
)

func (r Report) SaveToFile(path string) (string, error) {
	// If path is a directory, generate filename
	stat, err := os.Stat(path)
	if err == nil && stat.IsDir() {
		timestamp := r.Timestamp.Format("2006-01-02_15-04-05")
		filename := fmt.Sprintf("workmate-checkup_%s.txt", timestamp)
		path = filepath.Join(path, filename)
	}

	// If path doesn't exist and looks like a directory (ends with /), create it
	if err != nil && (path[len(path)-1] == '/' || path[len(path)-1] == filepath.Separator) {
		if err := os.MkdirAll(path, 0755); err != nil {
			return "", err
		}
		timestamp := r.Timestamp.Format("2006-01-02_15-04-05")
		filename := fmt.Sprintf("workmate-checkup_%s.txt", timestamp)
		path = filepath.Join(path, filename)
	}

	content := r.FormatText()

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return "", err
	}

	return path, nil
}

func DefaultReportPath() string {
	// Save to user's home directory or /tmp
	home, err := os.UserHomeDir()
	if err != nil {
		return "/tmp"
	}

	return filepath.Join(home, "workmate-checkups")
}
