//go:build windows
// +build windows

package services

import (
	"encoding/csv"
	"os/exec"
	"strings"
)

func listServices() ([]ServiceInfo, error) {
	// PowerShell: Get-Service as CSV
	cmd := exec.Command("powershell", "-NoProfile", "-Command",
		"Get-Service | Select-Object Name,Status,StartType,DisplayName | ConvertTo-Csv -NoTypeInformation")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(string(out), "\r\n", "\n")
	r := csv.NewReader(strings.NewReader(strings.TrimSpace(normalized)))
	rows, err := r.ReadAll()
	if err != nil {
		return nil, err
	}

	var services []ServiceInfo
	for i, row := range rows {
		if i == 0 { // skip header
			continue
		}
		if len(row) < 4 {
			continue
		}
		name := strings.TrimSpace(row[0])
		status := strings.ToLower(strings.TrimSpace(row[1]))
		startType := strings.ToLower(strings.TrimSpace(row[2]))
		description := strings.TrimSpace(row[3])

		services = append(services, ServiceInfo{
			Name:        name,
			Status:      windowsStatus(status),
			Enabled:     startType == "automatic",
			Description: description,
		})
	}

	return services, nil
}

func windowsStatus(s string) Status {
	switch s {
	case "running":
		return Active
	case "stopped":
		return Inactive
	default:
		return Unknown
	}
}
