// Package Managers (system/packages/managers.go)

package packages

import "os/exec"

type PackageManager string

const (
	APT     PackageManager = "apt"
	Pacman  PackageManager = "pacman"
	DNF     PackageManager = "dnf"
	Zypper  PackageManager = "zypper"
	Unknown PackageManager = "unknown"
)

func detectPackageManager() PackageManager {
	// Check which package manager is available
	managers := []struct {
		name PackageManager
		cmd  string
	}{
		{Pacman, "pacman"},
		{APT, "dpkg-query"},
		{DNF, "rpm"},
		{Zypper, "zypper"},
	}

	for _, pm := range managers {
		if _, err := exec.LookPath(pm.cmd); err == nil {
			return pm.name
		}
	}

	return Unknown
}
