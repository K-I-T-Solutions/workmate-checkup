//go:build linux
// +build linux

package disk

import (
	"encoding/json"
	"os/exec"
)

func getDisks() ([]Info, error) {
	cmd := exec.Command("lsblk", "-J", "-o", "NAME,SIZE,TYPE,MOUNTPOINT,FSTYPE")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var parsed lsblkOutput
	if err := json.Unmarshal(out, &parsed); err != nil {
		return nil, err
	}

	var result []Info
	for _, dev := range parsed.BlockDevices {
		collectDevices(dev, &result)
	}

	return result, nil
}
func collectDevices(dev lsblkDevice, result *[]Info) {
	info := Info{
		Name: dev.Name,
		Type: dev.Type,
		Size: dev.Size,
	}

	if dev.Mountpoint != nil {
		info.Mountpoint = *dev.Mountpoint
	}
	if dev.FSType != nil {
		info.FSType = *dev.FSType
	}

	// ---- HIER: Usage + Status setzen ----
	if info.Mountpoint != "" && info.Mountpoint != "[SWAP]" {
		totalGB, freeGB, err := getUsage(info.Mountpoint)
		if err == nil {
			info.UsedPct = usagePercent(totalGB, freeGB)
			info.Status = evaluate(info.UsedPct)
		} else {
			info.Status = OK // Fallback
		}
	} else {
		info.Status = OK
	}
	// -------------------------------------

	*result = append(*result, info)

	for _, child := range dev.Children {
		collectDevices(child, result)
	}
}
