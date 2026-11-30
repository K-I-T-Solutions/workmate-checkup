package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"kit.workmate/checkup.agent/system"
	"kit.workmate/checkup.agent/system/api"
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

		// .kit-Export
		writeKit = flag.Bool("kit", false, "Report zusätzlich als .kit-Datei (K.I.T.-Container, Typ checkup) speichern")
		kitCause = flag.String("anlass", "", "Anlass im .kit vermerken, z. B. vorher, nachher, ticket")

		// Login flag
		doLogin = flag.Bool("login", false, "Mit WorkmateOS via OIDC (Keycloak) anmelden")

		// Ticket flags
		createTicket   = flag.Bool("ticket", false, "Ticket in WorkmateOS erstellen")
		ticketTitle    = flag.String("title", "", "Ticket-Titel (Pflicht bei -ticket)")
		ticketPrio     = flag.String("priority", "medium", "Ticket-Priorität: low, medium, high, critical")
		ticketCat      = flag.String("category", "general", "Ticket-Kategorie")
		ticketReporter = flag.String("reporter", "", "Reporter E-Mail")
	)
	flag.Parse()

	if *doLogin {
		fmt.Println("Workmate Checkup Agent - Login")
		fmt.Println("==============================")
		if err := api.Login(""); err != nil {
			fmt.Println("Fehler:", err)
			os.Exit(1)
		}
		return
	}

	if *createTicket {
		if *ticketTitle == "" {
			fmt.Println("Fehler: -title ist Pflicht bei -ticket")
			os.Exit(1)
		}
		createTicketWithReport(*outputPath, *includeLogs, *includePackages,
			*includeServices, *includeCronJobs, *includeNetwork,
			*ticketTitle, *ticketPrio, *ticketCat, *ticketReporter)
		return
	}

	if *generateReport {
		generateFullReport(*outputPath, *includeLogs, *includePackages,
			*includeServices, *includeCronJobs, *includeNetwork, *writeKit, *kitCause)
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

func createTicketWithReport(outputPath string, includeLogs, includePackages,
	includeServices, includeCronJobs, includeNetwork bool,
	title, priority, category, reporter string) {

	fmt.Println("Workmate Checkup Agent - Ticket erstellen")
	fmt.Println("=========================================")
	fmt.Println()
	fmt.Println("Sammle Systemdaten...")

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

	// Lokal speichern
	savePath := outputPath
	if savePath == "" {
		savePath = report.DefaultReportPath()
		os.MkdirAll(savePath, 0755)
	}

	savedPath, err := rep.SaveToFile(savePath)
	if err != nil {
		fmt.Println("Fehler beim Speichern des Reports:", err)
		os.Exit(1)
	}
	fmt.Println("Report gespeichert:", savedPath)

	// Ticket erstellen
	fmt.Println("Erstelle Ticket in WorkmateOS...")

	client, err := api.NewClient()
	if err != nil {
		fmt.Println("Fehler bei der API-Authentifizierung:", err)
		fmt.Println("Tipp: Setze WORKMATE_API_TOKEN oder erstelle ~/.workmate/config.json")
		os.Exit(1)
	}

	ticket, err := client.CreateTicket(api.TicketRequest{
		Title:         title,
		Description:   rep.FormatText(),
		Priority:      priority,
		Category:      category,
		ReporterEmail: reporter,
	})
	if err != nil {
		fmt.Println("Fehler beim Erstellen des Tickets:", err)
		os.Exit(1)
	}

	fmt.Println()
	fmt.Println("Ticket erfolgreich erstellt!")
	fmt.Printf("  Ticket-ID: %v\n", ticket.ID)
	fmt.Printf("  Titel:     %s\n", ticket.Title)
	fmt.Printf("  Status:    %s\n", ticket.Status)
	fmt.Printf("  Priorität: %s\n", ticket.Priority)
}

func generateFullReport(outputPath string, includeLogs, includePackages,
	includeServices, includeCronJobs, includeNetwork, writeKit bool, kitCause string) {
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
	if writeKit {
		kitDir := outputPath
		if st, err := os.Stat(outputPath); err != nil || !st.IsDir() {
			kitDir = filepath.Dir(savedPath)
		}
		kitPath, err := rep.SaveKit(kitDir, kitCause)
		if err != nil {
			fmt.Println("Fehler beim Speichern der .kit-Datei:", err)
			os.Exit(1)
		}
		fmt.Println(".kit-Datei:", kitPath)
	}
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
