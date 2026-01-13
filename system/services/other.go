//go:build !linux
// +build !linux

// Services Other (system/services/other.go)
package services

import "errors"

func listServices() ([]ServiceInfo, error) {
	return nil, errors.New("service info ist nur auf Linux verfügbar")
}
