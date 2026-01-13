// Services Info (system/services/services.go)

package services

type ServiceInfo struct {
	Name        string
	Status      Status
	Enabled     bool
	Description string
}

type Info struct {
	Services []ServiceInfo
	Count    int
}

func GetAll() (Info, error) {
	services, err := listServices()
	if err != nil {
		return Info{}, err
	}

	return Info{
		Services: services,
		Count:    len(services),
	}, nil
}
