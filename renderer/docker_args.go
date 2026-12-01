package renderer

import (
	"path/filepath"
	"strconv"
	"strings"
)

// ContainerName returns the Podman container name for a server.
func ContainerName(serverName string) string {
	return "octyne-" + serverName
}

func dockerRestartFlag(policy string, maxRestarts int) string {
	switch policy {
	case "always":
		return "always"
	case "no":
		return "no"
	default:
		if maxRestarts <= 0 {
			return "on-failure"
		}
		return "on-failure:" + strconv.Itoa(maxRestarts)
	}
}

// DockerRunArgs builds the argument list for `podman run` (excluding the podman binary).
func DockerRunArgs(spec Spec, selinuxZ bool) ([]string, error) {
	dir, err := filepath.Abs(spec.Directory)
	if err != nil {
		return nil, err
	}
	mount := dir + ":/data"
	if selinuxZ {
		mount += ":Z"
	}
	name := ContainerName(spec.Name)
	args := []string{
		"run", "--detach", "--interactive", "--replace",
		"--name", name,
		"--network", "host",
		"--volume", mount,
		"--workdir", "/data",
	}
	if spec.CPULimit != "" {
		args = append(args, "--cpus", spec.CPULimit)
	}
	if spec.MemLimit != "" {
		args = append(args, "--memory", spec.MemLimit)
	}
	args = append(args, "--restart", dockerRestartFlag(spec.RestartPolicy, spec.MaxRestarts))
	cmdParts := strings.Fields(spec.Command)
	args = append(args, spec.Image)
	args = append(args, cmdParts...)
	return args, nil
}

// DockerAttachArgs builds arguments for `podman attach`.
func DockerAttachArgs(serverName string) []string {
	return []string{"attach", "--sig-proxy=false", "--detach-keys=", ContainerName(serverName)}
}