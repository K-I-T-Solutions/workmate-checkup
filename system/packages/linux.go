//go:build linux
// +build linux

// Packages Linux (system/packages/linux.go)
package packages

import (
	"bufio"
	"bytes"
	"errors"
	"os/exec"
	"strings"
)

func listPackages(manager PackageManager) ([]PackageInfo, error) {
	switch manager {
	case APT:
		return listAPTPackages()
	case Pacman:
		return listPacmanPackages()
	case DNF:
		return listDNFPackages()
	case Zypper:
		return listZypperPackages()
	default:
		return nil, errors.New("kein unterstützter Package Manager gefunden")
	}
}

func listAPTPackages() ([]PackageInfo, error) {
	// dpkg-query -W -f='${Package}\t${Version}\n'
	cmd := exec.Command("dpkg-query", "-W", "-f=${Package}\t${Version}\n")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	return parseTabSeparated(string(out)), nil
}

func listPacmanPackages() ([]PackageInfo, error) {
	// pacman -Q
	cmd := exec.Command("pacman", "-Q")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	return parseSpaceSeparated(string(out)), nil
}

func listDNFPackages() ([]PackageInfo, error) {
	// rpm -qa --queryformat '%{NAME}\t%{VERSION}-%{RELEASE}\n'
	cmd := exec.Command("rpm", "-qa", "--queryformat", "%{NAME}\t%{VERSION}-%{RELEASE}\n")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	return parseTabSeparated(string(out)), nil
}

func listZypperPackages() ([]PackageInfo, error) {
	// zypper packages --installed
	cmd := exec.Command("zypper", "packages", "--installed")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	return parseZypperOutput(string(out)), nil
}

func parseTabSeparated(output string) []PackageInfo {
	var packages []PackageInfo
	scanner := bufio.NewScanner(bytes.NewBufferString(output))

	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Split(line, "\t")
		if len(parts) >= 2 {
			packages = append(packages, PackageInfo{
				Name:    strings.TrimSpace(parts[0]),
				Version: strings.TrimSpace(parts[1]),
			})
		}
	}

	return packages
}

func parseSpaceSeparated(output string) []PackageInfo {
	var packages []PackageInfo
	scanner := bufio.NewScanner(bytes.NewBufferString(output))

	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			packages = append(packages, PackageInfo{
				Name:    fields[0],
				Version: fields[1],
			})
		}
	}

	return packages
}

func parseZypperOutput(output string) []PackageInfo {
	var packages []PackageInfo
	scanner := bufio.NewScanner(bytes.NewBufferString(output))

	// Skip header lines
	inData := false
	for scanner.Scan() {
		line := scanner.Text()

		// Look for the separator line
		if strings.HasPrefix(line, "---") {
			inData = true
			continue
		}

		if !inData {
			continue
		}

		// Parse pipe-separated format
		fields := strings.Split(line, "|")
		if len(fields) >= 3 {
			packages = append(packages, PackageInfo{
				Name:    strings.TrimSpace(fields[1]),
				Version: strings.TrimSpace(fields[2]),
			})
		}
	}

	return packages
}
