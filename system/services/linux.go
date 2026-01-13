//go:build linux
// +build linux

// Services Linux (system/services/linux.go)
package services

import (
	"os/exec"
	"strings"
)

func listServices() ([]ServiceInfo, error) {
	// systemctl list-units --type=service --all --no-pager --plain
	cmd := exec.Command("systemctl", "list-units", "--type=service", "--all", "--no-pager", "--plain")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	return parseServiceOutput(string(out)), nil
}

func parseServiceOutput(output string) []ServiceInfo {
	var services []ServiceInfo
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}

		// Skip header and footer lines
		if strings.HasPrefix(line, "UNIT") || strings.HasPrefix(line, "●") {
			continue
		}

		// Skip if not a .service unit
		if !strings.HasSuffix(fields[0], ".service") {
			continue
		}

		service := ServiceInfo{
			Name:   fields[0],
			Status: parseStatus(fields[3]),
		}

		// Get enabled status separately
		service.Enabled = isServiceEnabled(service.Name)

		// Description is everything after the 4th field
		if len(fields) > 4 {
			service.Description = strings.Join(fields[4:], " ")
		}

		services = append(services, service)
	}

	return services
}

func isServiceEnabled(serviceName string) bool {
	// systemctl is-enabled serviceName
	cmd := exec.Command("systemctl", "is-enabled", serviceName)
	out, err := cmd.Output()
	if err != nil {
		return false
	}

	status := strings.TrimSpace(string(out))
	return status == "enabled" || status == "static"
}
