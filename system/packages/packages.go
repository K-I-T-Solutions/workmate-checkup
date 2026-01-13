// Packages Info (system/packages/packages.go)

package packages

type PackageInfo struct {
	Name    string
	Version string
}

type Info struct {
	Manager  string // apt, pacman, dnf, zypper
	Packages []PackageInfo
	Count    int
}

func GetAll() (Info, error) {
	manager := detectPackageManager()
	packages, err := listPackages(manager)
	if err != nil {
		return Info{}, err
	}

	return Info{
		Manager:  string(manager),
		Packages: packages,
		Count:    len(packages),
	}, nil
}
