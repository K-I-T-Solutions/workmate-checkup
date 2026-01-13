//go:build linux
// +build linux

// Cronjobs Linux (system/cronjobs/linux.go)
package cronjobs

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func getUserCronJobs() ([]CronJob, error) {
	// crontab -l
	cmd := exec.Command("crontab", "-l")
	out, err := cmd.Output()
	if err != nil {
		// User might not have a crontab
		return []CronJob{}, nil
	}

	user := os.Getenv("USER")
	if user == "" {
		user = "current"
	}

	return parseCronOutput(string(out), user), nil
}

func getSystemCronJobs() ([]CronJob, error) {
	var jobs []CronJob

	// Check /etc/crontab
	if data, err := os.ReadFile("/etc/crontab"); err == nil {
		jobs = append(jobs, parseCronOutput(string(data), "system")...)
	}

	// Check /etc/cron.d/*
	cronDFiles, _ := filepath.Glob("/etc/cron.d/*")
	for _, file := range cronDFiles {
		if data, err := os.ReadFile(file); err == nil {
			baseName := filepath.Base(file)
			jobs = append(jobs, parseCronOutput(string(data), "system:"+baseName)...)
		}
	}

	return jobs, nil
}

func parseCronOutput(output string, user string) []CronJob {
	var jobs []CronJob
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Skip environment variable assignments
		if strings.Contains(line, "=") && !strings.HasPrefix(line, "@") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 6 {
			continue
		}

		// Check for special time strings (@reboot, @daily, etc.)
		var schedule, command string
		if strings.HasPrefix(fields[0], "@") {
			schedule = fields[0]
			command = strings.Join(fields[1:], " ")
		} else {
			// Standard cron format: min hour day month weekday command
			schedule = strings.Join(fields[0:5], " ")
			command = strings.Join(fields[5:], " ")
		}

		jobs = append(jobs, CronJob{
			User:     user,
			Schedule: schedule,
			Command:  command,
		})
	}

	return jobs
}
