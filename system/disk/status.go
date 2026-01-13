package disk

type Status string

const (
	OK   Status = "OK"
	WARN Status = "WARN"
	CRIT Status = "CRIT"
)

func usagePercent(totalGB, freeGB uint64) int {
	if totalGB == 0 {
		return 0
	}
	used := totalGB - freeGB
	return int((used * 100) / totalGB)
}

func evaluate(usedPct int) Status {
	switch {
	case usedPct >= 90:
		return CRIT
	case usedPct >= 80:
		return WARN
	default:
		return OK
	}
}
