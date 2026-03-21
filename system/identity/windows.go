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
	cmd := exec.Command("wmic", "bios", "get", "SerialNumber", "/value")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "SerialNumber=") {
			serial := strings.TrimPrefix(line, "SerialNumber=")
			serial = strings.TrimSpace(serial)
			if serial != "" && serial != "To Be Filled By O.E.M." {
				return serial, nil
			}
		}
	}
	return "", nil
}

func getMachineID() (string, error) {
	cmd := exec.Command("reg", "query",
		`HKEY_LOCAL_MACHINE\SOFTWARE\Microsoft\Cryptography`,
		"/v", "MachineGuid")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "MachineGuid") {
			fields := strings.Fields(line)
			if len(fields) >= 3 {
				return fields[len(fields)-1], nil
			}
		}
	}
	return "", nil
}
