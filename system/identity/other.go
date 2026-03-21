//go:build !linux && !windows
// +build !linux,!windows

package identity

import "errors"

func getHostname() (string, error) {
	return "", errors.New("hostname not supported on this OS")
}

func getSerialNumber() (string, error) {
	return "", errors.New("serial number not supported on this OS")
}

func getMachineID() (string, error) {
	return "", errors.New("serial number not supported on this OS")
}
