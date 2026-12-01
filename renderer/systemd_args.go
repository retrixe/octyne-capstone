package renderer

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// SystemdUnitName returns the systemd user unit name for a server.
func SystemdUnitName(serverName string) string {
	return "octyne-" + serverName + ".service"
}

// StdinFIFOPath returns the FIFO path used for console input.
func StdinFIFOPath(serverName string) string {
	base := os.Getenv("XDG_RUNTIME_DIR")
	if base == "" {
		base = "/run/user/" + strconv.Itoa(os.Getuid())
	}
	return filepath.Join(base, "octyne", serverName+".stdin")
}

func systemdRestartValue(policy string) string {
	switch policy {
	case "always", "no":
		return policy
	default:
		return "on-failure"
	}
}

// SystemdRunArgs builds arguments for `systemd-run --user` (excluding the binary).
func SystemdRunArgs(spec Spec, fifo string) ([]string, error) {
	// systemd-run appends .service when the suffix is omitted. Pass the stem so the
	// unit is octyne-<name>.service, matching systemctl and journalctl.
	unit := strings.TrimSuffix(SystemdUnitName(spec.Name), ".service")
	args := []string{
		"--user", "--unit", unit, "--quiet", "--collect",
		"-p", "WorkingDirectory=" + spec.Directory,
		"-p", "StandardOutput=journal",
		"-p", "StandardError=journal",
		"-p", "Restart=" + systemdRestartValue(spec.RestartPolicy),
		"-p", "RestartSec=1",
	}
	if spec.RestartPolicy == "on-failure" || spec.RestartPolicy == "" {
		burst := spec.MaxRestarts + 1
		if burst < 1 {
			burst = 4
		}
		args = append(args,
			"-p", "StartLimitBurst="+strconv.Itoa(burst),
			"-p", "StartLimitIntervalSec=1h",
		)
	}
	if spec.CPULimit != "" {
		cpu, err := strconv.ParseFloat(spec.CPULimit, 64)
		if err != nil {
			return nil, err
		}
		quota := int(cpu * 100)
		args = append(args, "-p", fmt.Sprintf("CPUQuota=%d%%", quota))
	}
	if spec.MemLimit != "" {
		args = append(args, "-p", "MemoryMax="+spec.MemLimit)
	}
	cmdParts := strings.Fields(spec.Command)
	args = append(args, "--", "/bin/sh", "-c", `exec "$@" <>"$0"`, fifo)
	args = append(args, cmdParts...)
	return args, nil
}