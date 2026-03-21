//go:build linux
// +build linux

// Network Linux (system/network/linux.go)
package network

import (
	"os"
	"os/exec"
	"regexp"
	"strings"
)

func getIPAddresses() ([]IPInfo, error) {
	// ip -o addr show
	cmd := exec.Command("ip", "-o", "addr", "show")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	return parseIPOutput(string(out)), nil
}

func parseIPOutput(output string) []IPInfo {
	var ips []IPInfo
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}

		// Skip loopback
		if fields[1] == "lo" {
			continue
		}

		// fields[1] = interface name
		// fields[2] = inet or inet6
		// fields[3] = IP address with CIDR

		ipType := "IPv4"
		if fields[2] == "inet6" {
			ipType = "IPv6"
		}

		// Extract IP address without CIDR suffix
		addr := strings.Split(fields[3], "/")[0]

		ips = append(ips, IPInfo{
			Interface: fields[1],
			Address:   addr,
			Type:      ipType,
		})
	}

	return ips
}

func getDNSServers() []DNSServer {
	// Read /etc/resolv.conf
	data, err := os.ReadFile("/etc/resolv.conf")
	if err != nil {
		return nil
	}

	var servers []DNSServer
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "nameserver") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				servers = append(servers, DNSServer{Address: fields[1]})
			}
		}
	}

	return servers
}

func getDefaultGateway() string {
	// ip route show default
	cmd := exec.Command("ip", "route", "show", "default")
	out, err := cmd.Output()
	if err != nil {
		return ""
	}

	// Output format: "default via 192.168.1.1 dev eth0 ..."
	fields := strings.Fields(string(out))
	if len(fields) >= 3 && fields[0] == "default" && fields[1] == "via" {
		return fields[2]
	}

	return ""
}

func pingHost(host string) PingResult {
	// ping -c 1 -W 2 host
	cmd := exec.Command("ping", "-c", "1", "-W", "2", host)
	out, err := cmd.Output()

	result := PingResult{Host: host}

	if err != nil {
		result.Success = false
		result.Error = err.Error()
		return result
	}

	result.Success = true
	result.Latency = extractLatency(string(out))
	return result
}

func extractLatency(output string) string {
	// Match "time=12.3 ms" (English) or "Zeit=12.3 ms" (German locale)
	re := regexp.MustCompile(`(?i)(?:time|zeit)=([0-9.]+)\s*ms`)
	matches := re.FindStringSubmatch(output)
	if len(matches) >= 2 {
		return matches[1] + " ms"
	}
	return "N/A"
}
