//go:build !linux && !windows
// +build !linux,!windows

// Network Other (system/network/other.go)
package network

import "errors"

func getIPAddresses() ([]IPInfo, error) {
	return nil, errors.New("network info ist nur auf Linux verfügbar")
}

func getDNSServers() []DNSServer {
	return nil
}

func getDefaultGateway() string {
	return ""
}

func pingHost(host string) PingResult {
	return PingResult{
		Host:    host,
		Success: false,
		Error:   "ping ist nur auf Linux verfügbar",
	}
}
