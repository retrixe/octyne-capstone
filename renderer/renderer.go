package renderer

import (
	"errors"
	"io"
	"time"
)

// Spec is the runtime description of a managed server process.
type Spec struct {
	Name, Directory, Command string
	Image, CPULimit, MemLimit string
	RestartPolicy             string
	MaxRestarts               int
}

// Stats holds CPU and memory usage for a running app.
type Stats struct {
	CPUUsage, RSSMemory float64
}

// Handle is one running app instance.
type Handle interface {
	Wait() (exitCode int, err error)
	StartedAt() time.Time
}

// ProcessRenderer starts and manages server processes.
type ProcessRenderer interface {
	Start(spec Spec) (Handle, error)
	Adopt(spec Spec) (Handle, bool)
	Attach(h Handle, output io.Writer) (stdin io.WriteCloser, err error)
	Stop(h Handle) error
	Kill(h Handle) error
	Stats(h Handle) (Stats, error)
}

// ErrUnknownRenderer is returned when For is called with an unsupported renderer name.
var ErrUnknownRenderer = errors.New("unknown renderer")

// For returns the ProcessRenderer for the given name.
func For(name string) (ProcessRenderer, error) {
	switch name {
	case "integrated", "":
		return &IntegratedRenderer{}, nil
	case "docker":
		return newDockerRenderer()
	case "systemd":
		return newSystemdRenderer()
	default:
		return nil, ErrUnknownRenderer
	}
}