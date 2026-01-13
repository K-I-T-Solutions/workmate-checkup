//go:build !linux
// +build !linux

// Packages Other (system/packages/other.go)
package packages

import "errors"

func listPackages(manager PackageManager) ([]PackageInfo, error) {
	return nil, errors.New("package info ist nur auf Linux verfügbar")
}
