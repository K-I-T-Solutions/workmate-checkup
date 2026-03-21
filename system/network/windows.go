//go:build windows
// +build windows

package network

import (
	"os"
	"os/exec"
	"regexp"
	"strings"
)

func getIPAddresses() ([]IPInfo, error) {
	cmd := exec.Command("netsh", "interface", "ip", "show", "address")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var ips []IPInfo
	var currentIface string
	reIface := regexp.MustCompile(`^Konfiguration für Interface "(.+)"`)
	reIfaceEN := regexp.MustCompile(`^Configuration for interface "(.+)"`)
	reIP := regexp.MustCompile(`IP-Adresse[.\s]+:\s+(\S+)|IP Address[.\s]+:\s+(\S+)`)

	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimRight(line, "\r")

		if m := reIface.FindStringSubmatch(line); m != nil {
			currentIface = m[1]
			continue
		}
		if m := reIfaceEN.FindStringSubmatch(line); m != nil {
			currentIface = m[1]
			continue
		}

		if m := reIP.FindStringSubmatch(line); m != nil {
			addr := m[1]
			if addr == "" {
				addr = m[2]
			}
			if addr != "" && !strings.HasPrefix(addr, "127.") {
				ipType := "IPv4"
				if strings.Contains(addr, ":") {
					ipType = "IPv6"
				}
				ips = append(ips, IPInfo{
					Interface: currentIface,
					Address:   addr,
					Type:      ipType,
				})
			}
		}
	}

	return ips, nil
}

func getDNSServers() []DNSServer {
	data, err := os.ReadFile(`C:\Windows\System32\drivers\etc\hosts`)
	if err == nil {
		_ = data // hosts file exists but we want resolv info
	}

	cmd := exec.Command("netsh", "dns", "show", "servers")
	out, err := cmd.Output()
	if err != nil {
		return nil
	}

	var servers []DNSServer
	reIP := regexp.MustCompile(`\b(\d{1,3}(?:\.\d{1,3}){3})\b`)
	for _, line := range strings.Split(string(out), "\n") {
		if m := reIP.FindString(line); m != "" {
			servers = append(servers, DNSServer{Address: m})
		}
	}
	return servers
}

func getDefaultGateway() string {
	cmd := exec.Command("powershell", "-NoProfile", "-Command",
		"(Get-NetRoute -DestinationPrefix '0.0.0.0/0' | Sort-Object RouteMetric | Select-Object -First 1).NextHop")
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func pingHost(host string) PingResult {
	// ping -n 1 -w 2000 host
	cmd := exec.Command("ping", "-n", "1", "-w", "2000", host)
	out, err := cmd.Output()
	result := PingResult{Host: host}
	if err != nil {
		result.Success = false
		result.Error = err.Error()
		return result
	}
	result.Success = true
	result.Latency = extractWindowsLatency(string(out))
	return result
}

func extractWindowsLatency(output string) string {
	// "Durchschnitt = 12ms" or "Average = 12ms"
	re := regexp.MustCompile(`(?i)(?:Durchschnitt|Average)\s*=\s*(\d+)\s*ms`)
	if m := re.FindStringSubmatch(output); len(m) >= 2 {
		return m[1] + " ms"
	}
	return "N/A"
}
