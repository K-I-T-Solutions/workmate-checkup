package disk

type Info struct {
	Name       string
	Type       string
	Size       string
	Mountpoint string
	FSType     string
	Status     Status

	UsedPct int
}

func GetAll() ([]Info, error) {
	return getDisks()
}
