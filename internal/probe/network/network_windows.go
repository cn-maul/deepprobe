//go:build windows

package network

import (
	"context"
	"net"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/cn-maul/deepprobe/internal/domain"
)

type NetworkProbe struct{}

func New() *NetworkProbe {
	return &NetworkProbe{}
}

func (p *NetworkProbe) Name() string {
	return "network"
}

func (p *NetworkProbe) Collect(ctx context.Context, req domain.CollectRequest) domain.ModuleResult {
	start := time.Now()
	result := domain.ModuleResult{
		Status: domain.StatusOK,
		Meta: domain.ModuleMeta{
			Privilege: "user",
			Source:    "iphlpapi",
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

	type IP_ADDR_STRING struct {
		Next      uintptr
		IpAddress [16]byte
	}

	fixedInfo := make([]byte, 20*1024)
	size := uint32(len(fixedInfo))

	iphlpapi := syscall.NewLazyDLL("iphlpapi.dll")
	ret, _, _ := iphlpapi.NewProc("GetNetworkParams").Call(
		uintptr(unsafe.Pointer(&fixedInfo[0])),
		uintptr(unsafe.Pointer(&size)),
	)

	if ret == 0 {
		type FIXED_INFO struct {
			HostName            [128 + 4]byte
			DomainName          [128 + 4]byte
			CurrentDNSServer    uintptr
			DNSServerList       IP_ADDR_STRING
			NodeType            uint32
			DomainSuffix        [128 + 4]byte
			PrimaryWinsServer   uintptr
			SecondaryWinsServer uintptr
			Proxy               uint32
			IpHlpVersion        uint32
		}

		info := (*FIXED_INFO)(unsafe.Pointer(&fixedInfo[0]))
		current := &info.DNSServerList

		for current != nil {
			ip := ""
			for i := 0; i < len(current.IpAddress) && current.IpAddress[i] != 0; i++ {
				ip += string(rune(current.IpAddress[i]))
			}
			if ip != "" {
				servers = append(servers, ip)
			}
			if current.Next == 0 {
				break
			}
			current = (*IP_ADDR_STRING)(unsafe.Pointer(current.Next))
		}
	}

	return servers
}
