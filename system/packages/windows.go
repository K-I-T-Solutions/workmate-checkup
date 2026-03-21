//go:build windows
// +build windows

package packages

import (
	"bufio"
	"bytes"
	"os/exec"
	"strings"
)

func listPackages(manager PackageManager) ([]PackageInfo, error) {
	switch manager {
	case Winget:
		return listWingetPackages()
	case Chocolatey:
		return listChocoPackages()
	case Scoop:
		return listScoopPackages()
	default:
		return listWingetPackages()
	}
}

func listWingetPackages() ([]PackageInfo, error) {
	cmd := exec.Command("winget", "list", "--disable-interactivity")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var packages []PackageInfo
	scanner := bufio.NewScanner(bytes.NewBufferString(string(out)))
	inData := false

	for scanner.Scan() {
		line := scanner.Text()
		// Header separator line contains dashes
		if strings.Contains(line, "---") {
			inData = true
			continue
		}
		if !inData || strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			packages = append(packages, PackageInfo{
				Name:    fields[0],
				Version: fields[len(fields)-1],
			})
		}
	}

	return packages, nil
}

func listChocoPackages() ([]PackageInfo, error) {
	cmd := exec.Command("choco", "list", "--local-only", "--no-color")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var packages []PackageInfo
	scanner := bufio.NewScanner(bytes.NewBufferString(string(out)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.Contains(line, "packages installed") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			packages = append(packages, PackageInfo{
				Name:    fields[0],
				Version: fields[1],
			})
		}
	}

	return packages, nil
}

func listScoopPackages() ([]PackageInfo, error) {
	cmd := exec.Command("powershell", "-NoProfile", "-Command", "scoop list")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var packages []PackageInfo
	scanner := bufio.NewScanner(bytes.NewBufferString(string(out)))
	inData := false
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "---") {
			inData = true
			continue
		}
		if !inData || line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			packages = append(packages, PackageInfo{
				Name:    fields[0],
				Version: fields[1],
			})
		}
	}

	return packages, nil
}
