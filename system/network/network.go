// Network Info (system/network/network.go)

package network

type IPInfo struct {
	Interface string
	Address   string
	Type      string // IPv4 or IPv6
}

type DNSServer struct {
	Address string
}

type PingResult struct {
	Host    string
	Success bool
	Latency string
	Error   string
}

type Info struct {
	IPs       []IPInfo
	DNS       []DNSServer
	PingTests []PingResult
	Gateway   string
}

func GetAll() (Info, error) {
	ips, err := getIPAddresses()
	if err != nil {
		return Info{}, err
	}

	dns := getDNSServers()
	gateway := getDefaultGateway()

	// Ping common targets
	pingTests := []PingResult{
		pingHost("8.8.8.8"),
		pingHost("1.1.1.1"),
		pingHost("google.com"),
	}

	return Info{
		IPs:       ips,
		DNS:       dns,
		PingTests: pingTests,
		Gateway:   gateway,
	}, nil
}
