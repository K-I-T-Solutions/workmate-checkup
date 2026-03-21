// Package Managers (system/packages/managers.go)

package packages

import "os/exec"

type PackageManager string

const (
	APT        PackageManager = "apt"
	Pacman     PackageManager = "pacman"
	DNF        PackageManager = "dnf"
	Zypper     PackageManager = "zypper"
	Winget     PackageManager = "winget"
	Chocolatey PackageManager = "chocolatey"
	Scoop      PackageManager = "scoop"
	Unknown    PackageManager = "unknown"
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
		{Winget, "winget"},
		{Chocolatey, "choco"},
		{Scoop, "scoop"},
	}

	for _, pm := range managers {
		if _, err := exec.LookPath(pm.cmd); err == nil {
			return pm.name
		}
	}

	return Unknown
}
