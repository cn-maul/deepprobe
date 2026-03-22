//go:build linux

package os

import (
	"bufio"
	"os"
	"strings"
)

func getDistribution() string {
	data, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return "Linux"
	}

	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "PRETTY_NAME=") {
			value := strings.TrimPrefix(line, "PRETTY_NAME=")
			value = strings.Trim(value, "\"")
			return value
		}
	}

	return "Linux"
}

func getVersion() string {
	data, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return ""
	}

	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "VERSION=") {
			value := strings.TrimPrefix(line, "VERSION=")
			value = strings.Trim(value, "\"")
			return value
		}
	}

	return ""
}

func getKernelVersion() string {
	data, err := os.ReadFile("/proc/version")
	if err != nil {
		return ""
	}

	fields := strings.Fields(string(data))
	if len(fields) >= 3 {
		return fields[2]
	}

	return ""
}

func getVirtualizationRole() string {
	if _, err := os.Stat("/.dockerenv"); err == nil {
		return "container"
	}

	data, err := os.ReadFile("/sys/class/dmi/id/product_name")
	if err == nil {
		product := strings.ToLower(strings.TrimSpace(string(data)))
		if strings.Contains(product, "kvm") || strings.Contains(product, "virtual") {
			return "vm"
		}
	}

	return "physical"
}
