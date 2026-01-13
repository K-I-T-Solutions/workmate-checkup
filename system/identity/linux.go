//go:build linux
// +build linux

package identity

import (
	"os"
	"strings"
)

func getHostname() (string, error) {
	return os.Hostname()
}

func getSerialNumber() (string, error) {
	data, err := os.ReadFile("/sys/class/dmi/id/product_serial")
	if err != nil {
		return "", err
	}

	serial := strings.TrimSpace(string(data))
	if serial == "" || serial == "To be filled by O.E.M." {
		return "", nil
	}

	return serial, nil
}

func getMachineID() (string, error) {
	data, err := os.ReadFile("/etc/machine-id")
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(data)), nil
}
