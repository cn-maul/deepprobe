//go:build linux

package cpu

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

func getVendor() string {
	data, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return ""
	}

	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "vendor_id") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				return strings.TrimSpace(parts[1])
			}
		}
	}

	return ""
}

func getModel() string {
	data, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return ""
	}

	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "model name") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				return strings.TrimSpace(parts[1])
			}
		}
	}

	return ""
}

func getPhysicalCores() int {
	data, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return 1
	}

	physicalIDs := make(map[string]bool)
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "physical id") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				id := strings.TrimSpace(parts[1])
				if id != "" && id != "0" {
					physicalIDs[id] = true
				}
			}
		}
	}

	if len(physicalIDs) == 0 {
		coreCount := 0
		scanner = bufio.NewScanner(strings.NewReader(string(data)))
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "cpu cores") {
				parts := strings.SplitN(line, ":", 2)
				if len(parts) == 2 {
					cores, err := strconv.Atoi(strings.TrimSpace(parts[1]))
					if err == nil {
						coreCount = cores
						break
					}
				}
			}
		}
		if coreCount > 0 {
			return coreCount
		}
		return 1
	}

	return len(physicalIDs) + 1
}

func getFrequency() int {
	data, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return 0
	}

	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "cpu MHz") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				var freq float64
				_, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
				if err == nil {
					return int(freq)
				}
			}
		}
	}

	return 0
}

func getInstructionSets() []string {
	data, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return []string{}
	}

	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "flags") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				flags := strings.Fields(parts[1])
				sets := []string{}
				for _, flag := range flags {
					switch flag {
					case "sse", "sse2", "sse3", "ssse3", "sse4_1", "sse4_2":
						sets = append(sets, strings.ToUpper(strings.ReplaceAll(flag, "_", "")))
					case "avx", "avx2", "avx512f":
						sets = append(sets, strings.ToUpper(flag))
					case "neon":
						sets = append(sets, "NEON")
					}
				}
				return sets
			}
		}
	}

	return []string{}
}
