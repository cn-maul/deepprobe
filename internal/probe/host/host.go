package host

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"time"

	"github.com/cn-maul/deepprobe/internal/domain"
)

type HostProbe struct{}

func New() *HostProbe {
	return &HostProbe{}
}

func (p *HostProbe) Name() string {
	return "host"
}

func (p *HostProbe) Collect(ctx context.Context, req domain.CollectRequest) domain.ModuleResult {
	start := time.Now()
	result := domain.ModuleResult{
		Status: domain.StatusOK,
		Meta: domain.ModuleMeta{
			Privilege: getPrivilegeLevel(),
			Source:    "os_api",
		},
	}

	data := make(map[string]interface{})

	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}
	data["hostname"] = hostname

	currentUser := os.Getenv("USERNAME")
	if currentUser == "" {
		currentUser = os.Getenv("USER")
	}
	if currentUser == "" {
		currentUser = "unknown"
	}
	data["current_user"] = currentUser

	loc := time.Now().Location().String()
	data["timezone"] = loc

	data["locale"] = "en_US"

	uptime, _ := getUptime()
	data["uptime"] = uptime

	data["privilege_level"] = getPrivilegeLevel()

	machineID, err := getMachineID()
	if err == nil {
		if !req.AllowSensitive {
			hash := sha256.Sum256([]byte(machineID))
			machineID = hex.EncodeToString(hash[:8])
		}
		data["machine_id"] = machineID
	}

	result.Data = data
	result.Meta.DurationMs = time.Since(start).Milliseconds()

	return result
}
