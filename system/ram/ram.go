package ram

type Info struct {
	TotalMB int
	FreeMB  int
	UsedPct int
	Status  Status
}

func GetInfo() (Info, error) {
	total, free, err := GetRAMInfo()
	if err != nil {
		return Info{}, err
	}

	usedPct, status := evaluate(total, free)

	return Info{
		TotalMB: total,
		FreeMB:  free,
		UsedPct: usedPct,
		Status:  status,
	}, nil
}
