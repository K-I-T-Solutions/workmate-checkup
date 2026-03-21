//go:build windows
// +build windows

package identity

import (
	"os"
	"os/exec"
	"strings"
)

func getHostname() (string, error) {
	return os.Hostname()
}

func getSerialNumber() (string, error) {
	cmd := exec.Command("powershell", "-NoProfile", "-Command",
		`(Get-CimInstance Win32_BIOS).SerialNumber`)
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	serial := strings.TrimSpace(string(out))
	if serial == "" || strings.EqualFold(serial, "To Be Filled By O.E.M.") {
		return "", nil
	}
	return serial, nil
}

func getMachineID() (string, error) {
	cmd := exec.Command("powershell", "-NoProfile", "-Command",
		`(Get-ItemProperty 'HKLM:\SOFTWARE\Microsoft\Cryptography').MachineGuid`)
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}
