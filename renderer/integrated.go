package renderer

import (
	"io"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"github.com/retrixe/octyne/system"
)

// IntegratedRenderer runs the app as a direct child process of Octyne.
type IntegratedRenderer struct{}

type integratedHandle struct {
	cmd       *exec.Cmd
	startedAt time.Time
}

func (h *integratedHandle) Wait() (int, error) {
	err := h.cmd.Wait()
	exitCode := 0
	if h.cmd.ProcessState != nil {
		exitCode = h.cmd.ProcessState.ExitCode()
	}
	return exitCode, err
}

func (h *integratedHandle) StartedAt() time.Time {
	return h.startedAt
}

// Start prepares the command; Attach starts it with stdio connected.
func (*IntegratedRenderer) Start(spec Spec) (Handle, error) {
	parts := strings.Fields(spec.Command)
	if len(parts) == 0 {
		parts = []string{""}
	}
	cmd := exec.Command(parts[0], parts[1:]...)
	cmd.Dir = spec.Directory
	return &integratedHandle{cmd: cmd}, nil
}

// Adopt always reports that nothing is running under this name.
func (*IntegratedRenderer) Adopt(_ Spec) (Handle, bool) {
	return nil, false
}

// Attach connects stdio and starts the prepared command.
func (*IntegratedRenderer) Attach(h Handle, output io.Writer) (io.WriteCloser, error) {
	ih := h.(*integratedHandle)
	stdin, err := ih.cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	ih.cmd.Stdout = output
	ih.cmd.Stderr = output
	err = ih.cmd.Start()
	if err != nil {
		return nil, err
	}
	ih.startedAt = time.Now()
	return stdin, nil
}

// Stop sends SIGTERM to the process.
func (*IntegratedRenderer) Stop(h Handle) error {
	ih := h.(*integratedHandle)
	if ih.cmd.Process == nil {
		return nil
	}
	return ih.cmd.Process.Signal(syscall.SIGTERM)
}

// Kill forcefully terminates the process.
func (*IntegratedRenderer) Kill(h Handle) error {
	ih := h.(*integratedHandle)
	if ih.cmd.Process == nil {
		return nil
	}
	return ih.cmd.Process.Kill()
}

// Stats reads CPU and RSS for the app PID.
func (*IntegratedRenderer) Stats(h Handle) (Stats, error) {
	ih := h.(*integratedHandle)
	if ih.cmd.Process == nil {
		return Stats{}, nil
	}
	ps, err := system.GetProcessStats(ih.cmd.Process.Pid)
	if err != nil {
		return Stats{}, err
	}
	return Stats{CPUUsage: ps.CPUUsage, RSSMemory: ps.RSSMemory}, nil
}