//go:build !linux

package renderer

import "fmt"

func newSystemdRenderer() (ProcessRenderer, error) {
	return nil, fmt.Errorf("systemd renderer is only supported on Linux")
}