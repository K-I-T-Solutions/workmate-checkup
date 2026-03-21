//go:build !linux && !windows
// +build !linux,!windows

// Services Other (system/services/other.go)
package services

import "errors"

func listServices() ([]ServiceInfo, error) {
	return nil, errors.New("service info ist nur auf Linux verfügbar")
}
