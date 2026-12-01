//go:build linux

package renderer

import (
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/retrixe/octyne/system"
)

type dockerRenderer struct {
	podman string
}

func newDockerRenderer() (ProcessRenderer, error) {
	path, err := exec.LookPath("podman")
	if err != nil {
		return nil, fmt.Errorf("podman not found in PATH: %w", err)
	}
	return &dockerRenderer{podman: path}, nil
}

type dockerHandle struct {
	spec       Spec
	startedAt  time.Time
	output     io.Writer
	replayLogs bool
	mu         sync.Mutex
	attach     *exec.Cmd
	attachIn   io.WriteCloser
}

func (h *dockerHandle) Wait() (int, error) {
	name := ContainerName(h.spec.Name)
	r := &dockerRenderer{podman: mustPodman()}
	notRunning := 0
	for {
		status, exitCode, _, err := r.inspect(name)
		if err != nil {
			notRunning++
			if notRunning >= 2 {
				return exitCode, err
			}
		} else if status != "running" {
			notRunning++
			if notRunning >= 2 {
				return exitCode, nil
			}
		} else {
			notRunning = 0
			h.mu.Lock()
			attachDead := h.attach == nil || h.attach.ProcessState != nil
			out := h.output
			h.mu.Unlock()
			if attachDead && out != nil {
				_ = h.startAttach(r.podman, out)
			}
		}
		time.Sleep(time.Second)
	}
}

func mustPodman() string {
	p, err := exec.LookPath("podman")
	if err != nil {
		return "podman"
	}
	return p
}

func (h *dockerHandle) StartedAt() time.Time {
	return h.startedAt
}

func (r *dockerRenderer) runPodman(args ...string) ([]byte, error) {
	cmd := exec.Command(r.podman, args...)
	return cmd.CombinedOutput()
}

func (r *dockerRenderer) inspect(name string) (status string, exitCode int, restarts int, err error) {
	out, err := r.runPodman("inspect", "--format",
		"{{.State.Status}} {{.State.ExitCode}} {{.State.RestartCount}}", name)
	if err != nil {
		return "", 0, 0, err
	}
	fields := strings.Fields(strings.TrimSpace(string(out)))
	if len(fields) < 3 {
		return "", 0, 0, fmt.Errorf("unexpected inspect output: %s", out)
	}
	status = fields[0]
	exitCode, _ = strconv.Atoi(fields[1])
	restarts, _ = strconv.Atoi(fields[2])
	return status, exitCode, restarts, nil
}

func (r *dockerRenderer) containerPID(name string) (int, error) {
	out, err := r.runPodman("inspect", "--format", "{{.State.Pid}}", name)
	if err != nil {
		return 0, err
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil || pid <= 0 {
		return 0, fmt.Errorf("invalid container pid: %s", out)
	}
	return pid, nil
}

func (r *dockerRenderer) containerStartedAt(name string) (time.Time, error) {
	out, err := r.runPodman("inspect", "--format", "{{.State.StartedAt}}", name)
	if err != nil {
		return time.Time{}, err
	}
	return time.Parse(time.RFC3339Nano, strings.TrimSpace(string(out)))
}

func (r *dockerRenderer) Start(spec Spec) (Handle, error) {
	selinux := exec.Command("selinuxenabled").Run() == nil
	args, err := DockerRunArgs(spec, selinux)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(r.podman, args...)
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("%w: %s", err, out)
	}
	startedAt, err := r.containerStartedAt(ContainerName(spec.Name))
	if err != nil {
		startedAt = time.Now()
	}
	return &dockerHandle{spec: spec, startedAt: startedAt}, nil
}

func (r *dockerRenderer) Adopt(spec Spec) (Handle, bool) {
	status, _, _, err := r.inspect(ContainerName(spec.Name))
	if err != nil || status != "running" {
		return nil, false
	}
	startedAt, err := r.containerStartedAt(ContainerName(spec.Name))
	if err != nil {
		startedAt = time.Now()
	}
	return &dockerHandle{spec: spec, startedAt: startedAt, replayLogs: true}, true
}

func (h *dockerHandle) startAttach(podman string, output io.Writer) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.attach != nil && h.attach.ProcessState == nil {
		return nil
	}
	args := DockerAttachArgs(h.spec.Name)
	cmd := exec.Command(podman, args...)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	cmd.Stdout = output
	cmd.Stderr = output
	if err := cmd.Start(); err != nil {
		return err
	}
	h.attach = cmd
	h.attachIn = stdin
	h.output = output
	return nil
}

func (r *dockerRenderer) Attach(h Handle, output io.Writer) (io.WriteCloser, error) {
	dh := h.(*dockerHandle)
	dh.mu.Lock()
	replay := dh.replayLogs
	dh.replayLogs = false
	dh.mu.Unlock()
	if replay {
		_, _ = r.runPodman("logs", "--tail", "200", ContainerName(dh.spec.Name))
	}
	if err := dh.startAttach(r.podman, output); err != nil {
		return nil, err
	}
	dh.mu.Lock()
	defer dh.mu.Unlock()
	return dh.attachIn, nil
}

func (r *dockerRenderer) Stop(h Handle) error {
	dh := h.(*dockerHandle)
	_, err := r.runPodman("stop", "--time", "30", ContainerName(dh.spec.Name))
	return err
}

func (r *dockerRenderer) Kill(h Handle) error {
	dh := h.(*dockerHandle)
	_, err := r.runPodman("stop", "--time", "0", ContainerName(dh.spec.Name))
	return err
}

func (r *dockerRenderer) Stats(h Handle) (Stats, error) {
	dh := h.(*dockerHandle)
	pid, err := r.containerPID(ContainerName(dh.spec.Name))
	if err != nil {
		return Stats{}, err
	}
	ps, err := system.GetProcessStats(pid)
	if err != nil {
		return Stats{}, err
	}
	return Stats{CPUUsage: ps.CPUUsage, RSSMemory: ps.RSSMemory}, nil
}