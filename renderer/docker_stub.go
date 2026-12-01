//go:build !linux

package renderer

import "fmt"

func newDockerRenderer() (ProcessRenderer, error) {
	return nil, fmt.Errorf("docker renderer is only supported on Linux")
}