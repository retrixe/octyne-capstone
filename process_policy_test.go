package main

import (
	"io"
	"testing"
	"time"

	"github.com/puzpuzpuz/xsync/v3"
)

func TestProcessNoRestartWhenPolicyNo(t *testing.T) {
	fr := newFakeRenderer()
	fr.startExit = 42
	out, in := io.Pipe()
	p := &Process{
		Name: "srv",
		ServerConfig: ServerConfig{
			Directory: ".", Command: "true",
			RestartPolicy: "no",
		},
		Renderer: fr,
		Output:   out,
		Input:    in,
	}
	c := testConnector()
	c.Processes.Store("srv", &ExposedProcess{Process: p, Clients: xsync.NewMapOf[chan interface{}, string]()})
	_ = p.StartProcess(c)
	deadline := time.Now().Add(2 * time.Second)
	for p.Online.Load() != 2 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if fr.starts.Load() != 1 {
		t.Fatalf("expected no restart, starts=%d", fr.starts.Load())
	}
	if p.Online.Load() != 2 {
		t.Fatal("expected failure state")
	}
}

func TestProcessDockerCrashDoesNotRestart(t *testing.T) {
	fr := newFakeRenderer()
	fr.startExit = 1
	out, in := io.Pipe()
	p := &Process{
		Name: "srv",
		ServerConfig: ServerConfig{
			Directory: ".", Command: "true",
			Renderer: "docker", Image: "alpine", RestartPolicy: "on-failure",
		},
		Renderer: fr,
		Output:   out,
		Input:    in,
	}
	c := testConnector()
	_ = p.StartProcess(c)
	deadline := time.Now().Add(2 * time.Second)
	for p.Online.Load() != 2 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if fr.starts.Load() != 1 {
		t.Fatalf("docker mode should not restart from Octyne, starts=%d", fr.starts.Load())
	}
}

func TestProcessGracefulExitResetsCrashes(t *testing.T) {
	fr := newFakeRenderer()
	fr.startExit = 0
	fr.exitAtStart = true
	out, in := io.Pipe()
	p := &Process{
		Name:         "srv",
		ServerConfig: ServerConfig{Directory: ".", Command: "true", RestartPolicy: "on-failure"},
		Renderer:     fr,
		Output:       out,
		Input:        in,
	}
	p.Crashes.Store(2)
	c := testConnector()
	_ = p.StartProcess(c)
	deadline := time.Now().Add(2 * time.Second)
	for p.Online.Load() != 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if p.Crashes.Load() != 0 {
		t.Fatalf("expected crashes reset, got %d", p.Crashes.Load())
	}
	if p.Online.Load() != 0 {
		t.Fatal("expected offline after clean stop")
	}
}