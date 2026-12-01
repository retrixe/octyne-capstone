//go:build linux

package renderer

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/retrixe/octyne/system"
)

type systemdRenderer struct{}

func newSystemdRenderer() (ProcessRenderer, error) {
	return &systemdRenderer{}, nil
}

type systemdHandle struct {
	spec        Spec
	unit        string
	fifo        string
	startedAt   time.Time
	journal     *exec.Cmd
	journalTail string
	mu          sync.Mutex
	stdin       io.WriteCloser
}

func (h *systemdHandle) Wait() (int, error) {
	notStopped := 0
	exitStatus := 0
	for {
		active, exitCode, running, err := h.showUnit()
		if err != nil {
			notStopped++
			if notStopped >= 2 {
				return exitStatus, err
			}
		} else if running {
			notStopped = 0
		} else {
			notStopped++
			exitStatus = exitCode
			if notStopped >= 2 {
				return exitStatus, nil
			}
		}
		_ = active
		time.Sleep(time.Second)
	}
}

func (h *systemdHandle) StartedAt() time.Time {
	return h.startedAt
}

func (h *systemdHandle) showUnit() (activeState string, exitCode int, running bool, err error) {
	cmd := exec.Command("systemctl", "--user", "show", h.unit,
		"-p", "ActiveState", "-p", "SubState", "-p", "ExecMainStatus")
	out, err := cmd.Output()
	if err != nil {
		return "", 0, false, err
	}
	props := map[string]string{}
	for _, line := range strings.Split(string(out), "\n") {
		if i := strings.Index(line, "="); i >= 0 {
			props[line[:i]] = line[i+1:]
		}
	}
	activeState = props["ActiveState"]
	sub := props["SubState"]
	exitCode, _ = strconv.Atoi(props["ExecMainStatus"])
	running = activeState == "active" ||
		(activeState == "activating" && sub == "auto-restart")
	return activeState, exitCode, running, nil
}

func ensureFIFO(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	return syscallMkfifo(path, 0600)
}

func (*systemdRenderer) Start(spec Spec) (Handle, error) {
	fifo := StdinFIFOPath(spec.Name)
	if err := ensureFIFO(fifo); err != nil {
		return nil, err
	}
	unit := SystemdUnitName(spec.Name)
	_ = exec.Command("systemctl", "--user", "reset-failed", unit).Run()
	args, err := SystemdRunArgs(spec, fifo)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command("systemd-run", args...)
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("%w: %s", err, out)
	}
	startedAt, _ := readUnitStartedAt(unit)
	if startedAt.IsZero() {
		startedAt = time.Now()
	}
	return &systemdHandle{spec: spec, unit: unit, fifo: fifo, startedAt: startedAt}, nil
}

func (*systemdRenderer) Adopt(spec Spec) (Handle, bool) {
	unit := SystemdUnitName(spec.Name)
	h := &systemdHandle{spec: spec, unit: unit, fifo: StdinFIFOPath(spec.Name)}
	_, _, running, err := h.showUnit()
	if err != nil || !running {
		return nil, false
	}
	startedAt, _ := readUnitStartedAt(unit)
	if startedAt.IsZero() {
		startedAt = time.Now()
	}
	h.startedAt = startedAt
	h.journalTail = "200"
	return h, true
}

func (h *systemdHandle) startJournal(output io.Writer) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.journal != nil && h.journal.ProcessState == nil {
		return nil
	}
	lines := h.journalTail
	if lines == "" {
		lines = "0"
	}
	cmd := exec.Command("journalctl", "--user", "--follow",
		"--unit", "octyne-"+h.spec.Name,
		"--output", "cat", "--lines", lines)
	cmd.Stdout = output
	cmd.Stderr = output
	if err := cmd.Start(); err != nil {
		return err
	}
	h.journal = cmd
	h.journalTail = "0"
	return nil
}

func (*systemdRenderer) Attach(h Handle, output io.Writer) (io.WriteCloser, error) {
	sh := h.(*systemdHandle)
	if err := sh.startJournal(output); err != nil {
		return nil, err
	}
	sh.mu.Lock()
	defer sh.mu.Unlock()
	f, err := os.OpenFile(sh.fifo, os.O_WRONLY, 0)
	if err != nil {
		return nil, err
	}
	sh.stdin = f
	return f, nil
}

func (*systemdRenderer) Stop(h Handle) error {
	sh := h.(*systemdHandle)
	return exec.Command("systemctl", "--user", "stop", sh.unit).Run()
}

func (*systemdRenderer) Kill(h Handle) error {
	sh := h.(*systemdHandle)
	_ = exec.Command("systemctl", "--user", "stop", "--no-block", sh.unit).Run()
	return exec.Command("systemctl", "--user", "kill", "--signal=KILL", sh.unit).Run()
}

func (*systemdRenderer) Stats(h Handle) (Stats, error) {
	sh := h.(*systemdHandle)
	cmd := exec.Command("systemctl", "--user", "show", sh.unit, "-p", "MainPID")
	out, err := cmd.Output()
	if err != nil {
		return Stats{}, err
	}
	line := strings.TrimSpace(string(out))
	if !strings.HasPrefix(line, "MainPID=") {
		return Stats{}, fmt.Errorf("unexpected systemctl output: %s", line)
	}
	pid, err := strconv.Atoi(line[len("MainPID="):])
	if err != nil || pid <= 0 {
		return Stats{}, fmt.Errorf("invalid MainPID: %s", line)
	}
	ps, err := system.GetProcessStats(pid)
	if err != nil {
		return Stats{}, err
	}
	return Stats{CPUUsage: ps.CPUUsage, RSSMemory: ps.RSSMemory}, nil
}

func readUnitStartedAt(unit string) (time.Time, error) {
	cmd := exec.Command("systemctl", "--user", "show", unit,
		"-p", "ActiveEnterTimestamp", "--timestamp=unix")
	out, err := cmd.Output()
	if err != nil {
		return time.Time{}, err
	}
	for _, line := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(line, "ActiveEnterTimestamp=") {
			sec, err := strconv.ParseInt(strings.TrimPrefix(line, "ActiveEnterTimestamp="), 10, 64)
			if err != nil {
				return time.Time{}, err
			}
			return time.Unix(sec, 0), nil
		}
	}
	return time.Time{}, fmt.Errorf("ActiveEnterTimestamp not found")
}