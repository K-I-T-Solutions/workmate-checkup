// System INFO (system/info.go)

package system

import (
	"runtime"

	"kit.workmate/checkup.agent/system/disk"
	"kit.workmate/checkup.agent/system/identity"
	"kit.workmate/checkup.agent/system/ram"
)

type SystemInfo struct {
	Hostname  string
	Serial    string
	MachineID string
	OS        string
	Arch      string
	CPUCores  int
	RAM       ram.Info
	Disks     []disk.Info
}

func GetSystemInfo() (SystemInfo, error) {
	hostname, err := identity.Hostname()
	if err != nil {
		return SystemInfo{}, err
	}

	ramInfo, err := ram.GetInfo()
	if err != nil {
		return SystemInfo{}, err
	}
	disks, err := disk.GetAll()
	if err != nil {
		return SystemInfo{}, err
	}

	serial, _ := identity.SerialNumber()
	machineID, _ := identity.MachineID()

	info := SystemInfo{
		Hostname:  hostname,
		Serial:    serial,
		MachineID: machineID,
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
		CPUCores:  runtime.NumCPU(),
		RAM:       ramInfo,
		Disks:     disks,
	}

	return info, nil
}
