//go:build !linux && !windows
// +build !linux,!windows

// Cronjobs Other (system/cronjobs/other.go)
package cronjobs

func getUserCronJobs() ([]CronJob, error) {
	return []CronJob{}, nil
}

func getSystemCronJobs() ([]CronJob, error) {
	return []CronJob{}, nil
}
