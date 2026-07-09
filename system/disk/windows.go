//go:build windows
// +build windows

package disk

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

type winDisk struct {
	DeviceID   string `json:"DeviceID"`
	FileSystem string `json:"FileSystem"`
	FreeSpace  *int64 `json:"FreeSpace"`
	Size       *int64 `json:"Size"`
}

func getDisks() ([]Info, error) {
	cmd := exec.Command("powershell", "-NoProfile", "-Command",
		`Get-CimInstance Win32_LogicalDisk | Select-Object DeviceID,FileSystem,FreeSpace,Size | ConvertTo-Json`)
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	// PowerShell returns an object if single disk, array if multiple
	raw := strings.TrimSpace(string(out))
	var disks []winDisk
	if strings.HasPrefix(raw, "[") {
		if err := json.Unmarshal([]byte(raw), &disks); err != nil {
			return nil, err
		}
	} else {
		var single winDisk
		if err := json.Unmarshal([]byte(raw), &single); err != nil {
			return nil, err
		}
		disks = []winDisk{single}
	}

	var result []Info
	for _, d := range disks {
		if d.DeviceID == "" {
			continue
		}
		var totalGB, freeGB uint64
		if d.Size != nil {
			totalGB = uint64(*d.Size) / (1024 * 1024 * 1024)
		}
		if d.FreeSpace != nil {
			freeGB = uint64(*d.FreeSpace) / (1024 * 1024 * 1024)
		}
		usedPct := usagePercent(totalGB, freeGB)
		result = append(result, Info{
			Name:       d.DeviceID,
			Type:       "disk",
			Size:       fmt.Sprintf("%d GB", totalGB),
			Mountpoint: d.DeviceID + `\`,
			FSType:     d.FileSystem,
			UsedPct:    usedPct,
			Status:     evaluate(usedPct),
		})
	}

	return result, nil
}
