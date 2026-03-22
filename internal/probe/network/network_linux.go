//go:build linux

package network

import (
	"bufio"
	"context"
	"net"
	"os"
	"strings"
	"time"

	"github.com/cn-maul/deepprobe/internal/domain"
)

func (p *NetworkProbe) Collect(ctx context.Context, req domain.CollectRequest) domain.ModuleResult {
	start := time.Now()
	result := domain.ModuleResult{
		Status: domain.StatusOK,
		Meta: domain.ModuleMeta{
			Privilege: "user",
			Source:    "netlink",
		},
	}

	interfaces := []interface{}{}
	dnsServers := []string{}

	ifaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range ifaces {
			addrs, err := iface.Addrs()
			if err != nil {
				continue
			}

			ipv4Addrs := []string{}
			ipv6Addrs := []string{}

			for _, addr := range addrs {
				if ipNet, ok := addr.(*net.IPNet); ok {
					if ipNet.IP.To4() != nil {
						ipv4Addrs = append(ipv4Addrs, ipNet.IP.String())
					} else {
						ipv6Addrs = append(ipv6Addrs, ipNet.IP.String())
					}
				}
			}

			macAddr := ""
			if !req.AllowSensitive {
				if iface.HardwareAddr != nil && len(iface.HardwareAddr) > 0 {
					parts := strings.Split(iface.HardwareAddr.String(), ":")
					if len(parts) >= 3 {
						macAddr = strings.Join(parts[:3], ":") + ":**:**:**"
					}
				}
			} else {
				macAddr = iface.HardwareAddr.String()
			}

			interfaces = append(interfaces, map[string]interface{}{
				"name":  iface.Name,
				"index": iface.Index,
				"up":    iface.Flags&net.FlagUp != 0,
				"mac":   macAddr,
				"ipv4":  ipv4Addrs,
				"ipv6":  ipv6Addrs,
			})
		}
	}

	dnsServers = getDNSServers()

	data := map[string]interface{}{
		"interfaces":  interfaces,
		"dns_servers": dnsServers,
	}

	result.Data = data
	result.Meta.DurationMs = time.Since(start).Milliseconds()

	return result
}

func getDNSServers() []string {
	servers := []string{}

	file, err := os.Open("/etc/resolv.conf")
	if err != nil {
		return servers
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[0] == "nameserver" {
			servers = append(servers, fields[1])
		}
	}

	return servers
}
