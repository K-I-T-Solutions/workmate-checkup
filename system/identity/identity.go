// System identity Info
package identity

func Hostname() (string, error) {
	return getHostname()
}

func SerialNumber() (string, error) {
	return getSerialNumber()
}

func MachineID() (string, error) {
	return getMachineID()
}
