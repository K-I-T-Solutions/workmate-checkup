//go:build windows
// +build windows

package cronjobs

import (
	"os/exec"
	"strings"
)

func getUserCronJobs() ([]CronJob, error) {
	// Scheduled Tasks des aktuellen Benutzers
	return queryScheduledTasks("/tn \\Microsoft\\Windows\\")
}

func getSystemCronJobs() ([]CronJob, error) {
	return queryScheduledTasks("")
}

func queryScheduledTasks(filter string) ([]CronJob, error) {
	args := []string{"/query", "/fo", "LIST", "/v"}
	cmd := exec.Command("schtasks", args...)
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var jobs []CronJob
	var current struct {
		name     string
		schedule string
		user     string
		command  string
	}

	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			if current.name != "" {
				if filter == "" || !strings.HasPrefix(current.name, `\Microsoft\`) {
					jobs = append(jobs, CronJob{
						User:     current.user,
						Schedule: current.schedule,
						Command:  current.command,
					})
				}
				current = struct {
					name, schedule, user, command string
				}{}
			}
			continue
		}

		if kv := splitKV(line); kv[0] != "" {
			switch {
			case strings.Contains(kv[0], "Aufgabenname") || strings.Contains(kv[0], "TaskName"):
				current.name = kv[1]
			case strings.Contains(kv[0], "Planen") || strings.Contains(kv[0], "Schedule"):
				current.schedule = kv[1]
			case strings.Contains(kv[0], "Ausführen als") || strings.Contains(kv[0], "Run As User"):
				current.user = kv[1]
			case strings.Contains(kv[0], "Auszuführende Aufgabe") || strings.Contains(kv[0], "Task To Run"):
				current.command = kv[1]
			}
		}
	}

	return jobs, nil
}

func splitKV(line string) [2]string {
	idx := strings.Index(line, ":")
	if idx < 0 {
		return [2]string{"", ""}
	}
	return [2]string{
		strings.TrimSpace(line[:idx]),
		strings.TrimSpace(line[idx+1:]),
	}
}
