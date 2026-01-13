// Sttus Badeges

package system

import (
	"kit.workmate/checkup.agent/system/disk"
	"kit.workmate/checkup.agent/system/ram"
)

type Status struct {
	RAM ram.Status
}

//RAM

func RAMStatusBadge(status ram.Status) string {
	switch status {
	case ram.OK:
		return "💚"
	case ram.WARN:
		return "💛"
	case ram.CRIT:
		return "❤️"
	default:
		return "🤍"
	}
}
func DiskStatusBadge(status disk.Status) string {
	switch status {
	case disk.OK:
		return "💚"
	case disk.WARN:
		return "💛"
	case disk.CRIT:
		return "❤️"
	default:
		return "🤍"
	}
}
