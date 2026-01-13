//go:build linux
// +build linux

// RAM Linux (system/ram/linux.go)
package ram

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

func GetRAMInfo() (totalMB int, freeMB int, err error) {
	file, err := os.Open("/proc/meminfo")
	if err != nil {
		return 0, 0, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		if strings.HasPrefix(line, "MemTotal:") {
			kb, _ := strconv.Atoi(fields[1])
			totalMB = kb / 1024
		}

		if strings.HasPrefix(line, "MemAvailable:") {
			kb, _ := strconv.Atoi(fields[1])
			freeMB = kb / 1024
		}
	}

	if err := scanner.Err(); err != nil {
		return 0, 0, err
	}

	return totalMB, freeMB, nil
}
