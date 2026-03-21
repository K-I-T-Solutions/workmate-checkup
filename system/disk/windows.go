//go:build windows
// +build windows

package disk

import (
	"encoding/csv"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

func getDisks() ([]Info, error) {
	// wmic logicaldisk /format:csv gibt: Node,Caption,FileSystem,FreeSpace,Size
	cmd := exec.Command("wmic", "logicaldisk", "get",
		"Caption,FileSystem,FreeSpace,Size", "/format:csv")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	// Normalize line endings
	normalized := strings.ReplaceAll(string(out), "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")

	r := csv.NewReader(strings.NewReader(strings.TrimSpace(normalized)))
	rows, err := r.ReadAll()
	if err != nil {
		return nil, err
	}

	var disks []Info
	for i, row := range rows {
		// Skip header row
		if i == 0 {
			continue
		}
		// Columns: Node, Caption, FileSystem, FreeSpace, Size
		if len(row) < 5 {
			continue
		}
		caption := strings.TrimSpace(row[1])
		if caption == "" {
			continue
		}

		sizeBytes, _ := strconv.ParseUint(strings.TrimSpace(row[4]), 10, 64)
		freeBytes, _ := strconv.ParseUint(strings.TrimSpace(row[3]), 10, 64)
		totalGB := sizeBytes / (1024 * 1024 * 1024)
		freeGB := freeBytes / (1024 * 1024 * 1024)

		usedPct := usagePercent(totalGB, freeGB)
		info := Info{
			Name:       caption,
			Type:       "disk",
			Size:       fmt.Sprintf("%d GB", totalGB),
			Mountpoint: caption + `\`,
			FSType:     strings.TrimSpace(row[2]),
			UsedPct:    usedPct,
			Status:     evaluate(usedPct),
		}
		disks = append(disks, info)
	}

	return disks, nil
}
