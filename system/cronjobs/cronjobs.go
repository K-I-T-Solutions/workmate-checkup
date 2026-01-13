// Cronjobs Info (system/cronjobs/cronjobs.go)

package cronjobs

type CronJob struct {
	User     string
	Schedule string
	Command  string
}

type Info struct {
	UserJobs   []CronJob
	SystemJobs []CronJob
	Count      int
}

func GetAll() (Info, error) {
	userJobs, err := getUserCronJobs()
	if err != nil {
		// Non-fatal - user might not have cron jobs
		userJobs = []CronJob{}
	}

	systemJobs, err := getSystemCronJobs()
	if err != nil {
		// Non-fatal
		systemJobs = []CronJob{}
	}

	return Info{
		UserJobs:   userJobs,
		SystemJobs: systemJobs,
		Count:      len(userJobs) + len(systemJobs),
	}, nil
}
