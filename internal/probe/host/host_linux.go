//go:build linux

package host

import (
	"fmt"
	"os"
	"strings"
	"syscall"
)

func getUptime() (int64, error) {
	var info syscall.Sysinfo_t
	if err := syscall.Sysinfo(&info); err != nil {
		return 0, err
	}
	return int64(info.Uptime), nil
}

func getPrivilegeLevel() string {
	if os.Geteuid() == 0 {
		return "root"
	}
	return "user"
}

func getMachineID() (string, error) {
	data, err := os.ReadFile("/etc/machine-id")
	if err == nil {
		return strings.TrimSpace(string(data)), nil
	}

	data, err = os.ReadFile("/var/lib/dbus/machine-id")
	if err == nil {
		return strings.TrimSpace(string(data)), nil
	}

	return "", fmt.Errorf("machine-id not found")
}
