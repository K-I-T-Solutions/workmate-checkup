//go:build windows
// +build windows

package ram

import (
	"os/exec"
	"strconv"
	"strings"
)

func GetRAMInfo() (totalMB int, freeMB int, err error) {
	cmd := exec.Command("wmic", "OS", "get",
		"TotalVisibleMemorySize,FreePhysicalMemory", "/format:value")
	out, err := cmd.Output()
	if err != nil {
		return 0, 0, err
	}

	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "FreePhysicalMemory=") {
			kb, _ := strconv.Atoi(strings.TrimPrefix(line, "FreePhysicalMemory="))
			freeMB = kb / 1024
		}
		if strings.HasPrefix(line, "TotalVisibleMemorySize=") {
			kb, _ := strconv.Atoi(strings.TrimPrefix(line, "TotalVisibleMemorySize="))
			totalMB = kb / 1024
		}
	}

	return totalMB, freeMB, nil
}
