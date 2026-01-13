// Report Formatting (system/report/format.go)

package report

import (
	"fmt"
	"strings"
)

func (r Report) FormatText() string {
	var sb strings.Builder

	// Header
	sb.WriteString(strings.Repeat("=", 80) + "\n")
	sb.WriteString("WORKMATE SYSTEM CHECKUP REPORT\n")
	sb.WriteString(fmt.Sprintf("Erstellt am: %s\n", r.Timestamp.Format("2006-01-02 15:04:05")))
	sb.WriteString(strings.Repeat("=", 80) + "\n\n")

	// System Info Section
	sb.WriteString("### SYSTEMINFORMATIONEN ###\n")
	sb.WriteString(fmt.Sprintf("Hostname:    %s\n", r.SystemInfo.Hostname))
	if r.SystemInfo.Serial != "" {
		sb.WriteString(fmt.Sprintf("Serial:      %s\n", r.SystemInfo.Serial))
	}
	sb.WriteString(fmt.Sprintf("Machine-ID:  %s\n", r.SystemInfo.MachineID))
	sb.WriteString(fmt.Sprintf("OS:          %s\n", r.SystemInfo.OS))
	sb.WriteString(fmt.Sprintf("Architektur: %s\n", r.SystemInfo.Arch))
	sb.WriteString(fmt.Sprintf("CPU-Kerne:   %d\n", r.SystemInfo.CPUCores))
	sb.WriteString(fmt.Sprintf("RAM:         %d MB total / %d MB frei (%d%% genutzt)\n",
		r.SystemInfo.RAM.TotalMB, r.SystemInfo.RAM.FreeMB, r.SystemInfo.RAM.UsedPct))

	// Disks
	if len(r.SystemInfo.Disks) > 0 {
		sb.WriteString("\nFestplatten:\n")
		for _, d := range r.SystemInfo.Disks {
			mp := d.Mountpoint
			if mp == "" {
				mp = "kein MountPoint"
			}
			fs := d.FSType
			if fs == "" {
				fs = "kein Filesystem"
			}
			sb.WriteString(fmt.Sprintf("  - %s [%s] %s | Mountpoint: %s | FS: %s | Used: %d%%\n",
				d.Name, d.Type, d.Size, mp, fs, d.UsedPct))
		}
	}
	sb.WriteString("\n")

	// Network Section
	if len(r.Network.IPs) > 0 {
		sb.WriteString("### NETZWERK ###\n")

		sb.WriteString("IP-Adressen:\n")
		for _, ip := range r.Network.IPs {
			sb.WriteString(fmt.Sprintf("  - %s: %s (%s)\n", ip.Interface, ip.Address, ip.Type))
		}

		if len(r.Network.DNS) > 0 {
			sb.WriteString("\nDNS-Server:\n")
			for _, dns := range r.Network.DNS {
				sb.WriteString(fmt.Sprintf("  - %s\n", dns.Address))
			}
		}

		if r.Network.Gateway != "" {
			sb.WriteString(fmt.Sprintf("\nDefault Gateway: %s\n", r.Network.Gateway))
		}

		if len(r.Network.PingTests) > 0 {
			sb.WriteString("\nPing-Tests:\n")
			for _, ping := range r.Network.PingTests {
				status := "✓"
				info := ping.Latency
				if !ping.Success {
					status = "✗"
					info = "FAILED"
				}
				sb.WriteString(fmt.Sprintf("  %s %s: %s\n", status, ping.Host, info))
			}
		}
		sb.WriteString("\n")
	}

	// Services Section
	if r.Services.Count > 0 {
		sb.WriteString("### SYSTEMD SERVICES ###\n")
		sb.WriteString(fmt.Sprintf("Gesamt: %d Services\n\n", r.Services.Count))

		for _, s := range r.Services.Services {
			enabled := "disabled"
			if s.Enabled {
				enabled = "enabled"
			}
			sb.WriteString(fmt.Sprintf("  - %s: %s (%s)\n", s.Name, s.Status, enabled))
		}
		sb.WriteString("\n")
	}

	// Packages Section
	if r.Packages.Count > 0 {
		sb.WriteString("### INSTALLIERTE PAKETE ###\n")
		sb.WriteString(fmt.Sprintf("Package Manager: %s\n", r.Packages.Manager))
		sb.WriteString(fmt.Sprintf("Gesamt: %d Pakete\n\n", r.Packages.Count))

		for _, pkg := range r.Packages.Packages {
			sb.WriteString(fmt.Sprintf("  - %s (%s)\n", pkg.Name, pkg.Version))
		}
		sb.WriteString("\n")
	}

	// CronJobs Section
	if r.CronJobs.Count > 0 {
		sb.WriteString("### CRON JOBS ###\n")
		sb.WriteString(fmt.Sprintf("Gesamt: %d Jobs\n\n", r.CronJobs.Count))

		if len(r.CronJobs.UserJobs) > 0 {
			sb.WriteString("Benutzer-Jobs:\n")
			for _, job := range r.CronJobs.UserJobs {
				sb.WriteString(fmt.Sprintf("  - [%s] %s: %s\n", job.User, job.Schedule, job.Command))
			}
			sb.WriteString("\n")
		}

		if len(r.CronJobs.SystemJobs) > 0 {
			sb.WriteString("System-Jobs:\n")
			for _, job := range r.CronJobs.SystemJobs {
				sb.WriteString(fmt.Sprintf("  - [%s] %s: %s\n", job.User, job.Schedule, job.Command))
			}
			sb.WriteString("\n")
		}
	}

	// Logs Section
	if r.Logs.Count > 0 {
		sb.WriteString("### SYSTEMD LOGS ###\n")
		sb.WriteString(fmt.Sprintf("Einträge: %d (seit %s)\n\n", r.Logs.Count, r.Logs.Since.Format("15:04:05")))

		for _, entry := range r.Logs.Entries {
			unit := entry.Unit
			if unit == "" {
				unit = "system"
			}
			sb.WriteString(fmt.Sprintf("[%s] [%s] %s: %s\n",
				entry.Timestamp, entry.Priority, unit, entry.Message))
		}
		sb.WriteString("\n")
	}

	// Footer
	sb.WriteString(strings.Repeat("=", 80) + "\n")
	sb.WriteString("Ende des Reports\n")

	return sb.String()
}
