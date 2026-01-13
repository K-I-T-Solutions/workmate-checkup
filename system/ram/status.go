package ram

type Status string

const (
	OK   Status = "OK"
	WARN Status = "WARN"
	CRIT Status = "CRIT"
)

func usagePercent(totalMB, freeMB int) int {
	if totalMB <= 0 {
		return 0
	}
	used := totalMB - freeMB
	return (used * 100) / totalMB
}

func evaluate(totalMB, freeMB int) (usedPct int, status Status) {
	if totalMB == 0 {
		return 0, "?"
	}
	used := totalMB - freeMB
	usedPct = (used * 100) / totalMB
	switch {
	case usedPct >= 90:
		status = CRIT
	case usedPct >= 80:
		status = WARN
	default:
		status = OK
	}
	return
}
