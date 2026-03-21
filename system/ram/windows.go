//go:build windows
// +build windows

package ram

import (
	"os/exec"
	"strconv"
	"strings"
)

func GetRAMInfo() (totalMB int, freeMB int, err error) {
	cmd := exec.Command("powershell", "-NoProfile", "-Command",
		`$os = Get-CimInstance Win32_OperatingSystem; Write-Output "$($os.TotalVisibleMemorySize) $($os.FreePhysicalMemory)"`)
	out, err := cmd.Output()
	if err != nil {
		return 0, 0, err
	}

	fields := strings.Fields(strings.TrimSpace(string(out)))
	if len(fields) >= 2 {
		totalKB, _ := strconv.Atoi(fields[0])
		freeKB, _ := strconv.Atoi(fields[1])
		totalMB = totalKB / 1024
		freeMB = freeKB / 1024
	}

	return totalMB, freeMB, nil
}
