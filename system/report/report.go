// Report Generation (system/report/report.go)

package report

import (
	"time"

	"kit.workmate/checkup.agent/system"
	"kit.workmate/checkup.agent/system/cronjobs"
	"kit.workmate/checkup.agent/system/logs"
	"kit.workmate/checkup.agent/system/network"
	"kit.workmate/checkup.agent/system/packages"
	"kit.workmate/checkup.agent/system/services"
)

type Report struct {
	Timestamp  time.Time
	SystemInfo system.SystemInfo
	Logs       logs.Info
	Packages   packages.Info
	Services   services.Info
	CronJobs   cronjobs.Info
	Network    network.Info
}

type Options struct {
	IncludeLogs     bool
	IncludePackages bool
	IncludeServices bool
	IncludeCronJobs bool
	IncludeNetwork  bool
	LogDuration     time.Duration
}

func Generate(opts Options) (Report, error) {
	report := Report{
		Timestamp: time.Now(),
	}

	// Always include basic system info
	sysInfo, err := system.GetSystemInfo()
	if err != nil {
		return Report{}, err
	}
	report.SystemInfo = sysInfo

	// Conditionally include other sections (non-fatal errors)
	if opts.IncludeLogs {
		logsInfo, _ := logs.GetLogs(opts.LogDuration)
		report.Logs = logsInfo
	}

	if opts.IncludePackages {
		packagesInfo, _ := packages.GetAll()
		report.Packages = packagesInfo
	}

	if opts.IncludeServices {
		servicesInfo, _ := services.GetAll()
		report.Services = servicesInfo
	}

	if opts.IncludeCronJobs {
		cronInfo, _ := cronjobs.GetAll()
		report.CronJobs = cronInfo
	}

	if opts.IncludeNetwork {
		netInfo, _ := network.GetAll()
		report.Network = netInfo
	}

	return report, nil
}
