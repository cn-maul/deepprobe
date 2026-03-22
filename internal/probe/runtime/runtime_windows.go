//go:build windows

package runtime

import (
	"os/exec"
	"strings"
)

func detectGo() interface{} {
	cmd := exec.Command("go", "version")
	output, err := cmd.Output()
	if err != nil {
		return nil
	}

	version := strings.TrimSpace(string(output))
	parts := strings.Fields(version)
	if len(parts) >= 3 {
		return map[string]interface{}{
			"version": strings.TrimPrefix(parts[2], "go"),
			"path":    "go",
		}
	}
	return nil
}

func detectPython() interface{} {
	cmd := exec.Command("python", "--version")
	output, err := cmd.Output()
	if err != nil {
		cmd = exec.Command("python3", "--version")
		output, err = cmd.Output()
		if err != nil {
			return nil
		}
	}

	version := strings.TrimSpace(string(output))
	parts := strings.Fields(version)
	if len(parts) >= 2 {
		return map[string]interface{}{
			"version": parts[1],
			"path":    "python",
		}
	}
	return nil
}

func detectNode() interface{} {
	cmd := exec.Command("node", "--version")
	output, err := cmd.Output()
	if err != nil {
		return nil
	}

	version := strings.TrimSpace(string(output))
	return map[string]interface{}{
		"version": strings.TrimPrefix(version, "v"),
		"path":    "node",
	}
}

func detectJava() interface{} {
	cmd := exec.Command("java", "-version")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil
	}

	lines := strings.Split(string(output), "\n")
	if len(lines) > 0 {
		version := lines[0]
		if strings.Contains(version, "\"") {
			parts := strings.Split(version, "\"")
			if len(parts) >= 2 {
				return map[string]interface{}{
					"version": parts[1],
					"path":    "java",
				}
			}
		}
	}
	return nil
}

func detectDocker() interface{} {
	cmd := exec.Command("docker", "--version")
	output, err := cmd.Output()
	if err != nil {
		return nil
	}

	version := strings.TrimSpace(string(output))
	parts := strings.Fields(version)
	if len(parts) >= 3 {
		return map[string]interface{}{
			"version": strings.TrimSuffix(parts[2], ","),
			"path":    "docker",
		}
	}
	return nil
}
