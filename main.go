package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"kit.workmate/checkup.agent/system"
	"kit.workmate/checkup.agent/system/report"
)

func main() {
	// Command-line flags
	var (
		generateReport  = flag.Bool("report", false, "Erstelle einen vollständigen Report")
		outputPath      = flag.String("output", "", "Pfad für Report-Datei (Standard: ~/workmate-checkups)")
		includeLogs     = flag.Bool("logs", true, "Systemd Logs einbeziehen")
		includePackages = flag.Bool("packages", false, "Installierte Pakete einbeziehen")
		includeServices = flag.Bool("services", false, "Systemd Services einbeziehen")
		includeCronJobs = flag.Bool("cronjobs", false, "Cron Jobs einbeziehen")
		includeNetwork  = flag.Bool("network", true, "Netzwerk-Informationen einbeziehen")
	)
	flag.Parse()

	if *generateReport {
		generateFullReport(*outputPath, *includeLogs, *includePackages,
			*includeServices, *includeCronJobs, *includeNetwork)
		return
	}

	// Default behavior: display basic info to console
	displayBasicInfo()
}

func displayBasicInfo() {
	fmt.Println("Workmate Checkup Agent")
	fmt.Println("======================")
	fmt.Println()

	info, err := system.GetSystemInfo()
	if err != nil {
		fmt.Println("Systeminfo konnte nicht ermittelt werden:", err)
		return
	}

	fmt.Println("Hostname:", info.Hostname)

	if info.Serial != "" {
		fmt.Println("Serial:", info.Serial)
	} else {
		fmt.Println("Serial: <nicht gesetzt>")
	}

	fmt.Println("Machine-ID:", info.MachineID)
	fmt.Println("OS:", info.OS)
	fmt.Println("Arch:", info.Arch)
	fmt.Println("CPU-Kerne:", info.CPUCores)
	fmt.Printf(
		"RAM: %d MB total / %d MB frei (%d%% genutzt) %s\n",
		info.RAM.TotalMB,
		info.RAM.FreeMB,
		info.RAM.UsedPct,
		system.RAMStatusBadge(info.RAM.Status),
	)
	fmt.Println("Disks:")
	for _, d := range info.Disks {
		mp := d.Mountpoint
		if mp == "" {
			mp = "kein MountPoint"
		}
		fs := d.FSType
		if fs == "" {
			fs = "kein Filesystem"
		}
		fmt.Printf(
			" - %s | [%s] | size= %s | Mountpoint= %s | FS= %s | Used=%d%% %s\n",
			d.Name,
			d.Type,
			d.Size,
			mp,
			fs,
			d.UsedPct,
			system.DiskStatusBadge(d.Status),
		)
	}
}

func generateFullReport(outputPath string, includeLogs, includePackages,
	includeServices, includeCronJobs, includeNetwork bool) {
	fmt.Println("Workmate Checkup Agent - Report Generation")
	fmt.Println("===========================================")
	fmt.Println()
	fmt.Println("Erstelle Report...")

	opts := report.Options{
		IncludeLogs:     includeLogs,
		IncludePackages: includePackages,
		IncludeServices: includeServices,
		IncludeCronJobs: includeCronJobs,
		IncludeNetwork:  includeNetwork,
		LogDuration:     30 * time.Minute,
	}

	rep, err := report.Generate(opts)
	if err != nil {
		fmt.Println("Fehler beim Erstellen des Reports:", err)
		os.Exit(1)
	}

	// Determine output path
	if outputPath == "" {
		outputPath = report.DefaultReportPath()
		os.MkdirAll(outputPath, 0755)
	}

	// Save report
	savedPath, err := rep.SaveToFile(outputPath)
	if err != nil {
		fmt.Println("Fehler beim Speichern des Reports:", err)
		os.Exit(1)
	}

	// Display summary
	fmt.Println()
	fmt.Println("Report erfolgreich erstellt!")
	fmt.Println("Gespeichert unter:", savedPath)
	fmt.Println()
	fmt.Println("Zusammenfassung:")
	fmt.Printf("  - System: %s (%s)\n", rep.SystemInfo.Hostname, rep.SystemInfo.OS)
	if len(rep.Network.IPs) > 0 {
		fmt.Printf("  - Netzwerk: %d IP-Adressen\n", len(rep.Network.IPs))
	}
	if rep.Services.Count > 0 {
		fmt.Printf("  - Services: %d\n", rep.Services.Count)
	}
	if rep.Packages.Count > 0 {
		fmt.Printf("  - Pakete: %d (%s)\n", rep.Packages.Count, rep.Packages.Manager)
	}
	if rep.CronJobs.Count > 0 {
		fmt.Printf("  - Cron Jobs: %d\n", rep.CronJobs.Count)
	}
	if rep.Logs.Count > 0 {
		fmt.Printf("  - Log-Einträge: %d\n", rep.Logs.Count)
	}
}
