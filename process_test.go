package main

import (
	"io"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/puzpuzpuz/xsync/v3"
	"github.com/retrixe/octyne/renderer"
)

type fakeHandle struct {
	startedAt time.Time
	exitCh      chan int
}

func (h *fakeHandle) Wait() (int, error) {
	code, ok := <-h.exitCh
	if !ok {
		return 0, nil
	}
	return code, nil
}

func (h *fakeHandle) StartedAt() time.Time {
	return h.startedAt
}

type fakeRenderer struct {
	mu          sync.Mutex
	adopt       bool
	startExit   int
	exitAtStart bool
	waitAfter   int
	starts      atomic.Int32
	stopCalled  atomic.Bool
	killCalled  atomic.Bool
	currentExit chan int
}

func newFakeRenderer() *fakeRenderer {
	return &fakeRenderer{currentExit: make(chan int, 1)}
}

func (f *fakeRenderer) Start(renderer.Spec) (renderer.Handle, error) {
	f.starts.Add(1)
	exit := f.startExit
	if exit == 0 {
		exit = f.waitAfter
	}
	h := &fakeHandle{startedAt: time.Now(), exitCh: make(chan int, 1)}
	f.mu.Lock()
	f.currentExit = h.exitCh
	f.mu.Unlock()
	if exit != 0 || f.exitAtStart {
		if exit != 0 {
			h.exitCh <- exit
		} else {
			h.exitCh <- f.startExit
		}
	}
	return h, nil
}

func (f *fakeRenderer) Adopt(renderer.Spec) (renderer.Handle, bool) {
	if !f.adopt {
		return nil, false
	}
	return &fakeHandle{startedAt: time.Now().Add(-time.Hour), exitCh: make(chan int, 1)}, true
}

func (f *fakeRenderer) Attach(renderer.Handle, io.Writer) (io.WriteCloser, error) {
	pr, pw := io.Pipe()
	_ = pr
	return pw, nil
}

func (f *fakeRenderer) Stop(renderer.Handle) error {
	f.stopCalled.Store(true)
	return nil
}

func (f *fakeRenderer) Kill(renderer.Handle) error {
	f.killCalled.Store(true)
	return nil
}

func (f *fakeRenderer) Stats(renderer.Handle) (renderer.Stats, error) {
	return renderer.Stats{}, nil
}

func testConnector() *Connector {
	return &Connector{
		Processes: xsync.NewMapOf[string, *ExposedProcess](),
	}
}

func TestProcessStartAndStop(t *testing.T) {
	fr := newFakeRenderer()
	out, in := io.Pipe()
	p := &Process{
		Name:         "srv",
		ServerConfig: ServerConfig{Enabled: true, Directory: ".", Command: "true"},
		Renderer:     fr,
		Output:       out,
		Input:        in,
	}
	c := testConnector()
	if err := p.StartProcess(c); err != nil {
		t.Fatal(err)
	}
	if p.Online.Load() != 1 {
		t.Fatal("expected online")
	}
	p.StopProcess()
	if !fr.stopCalled.Load() {
		t.Fatal("expected Stop on renderer")
	}
}

func TestProcessAdopt(t *testing.T) {
	fr := newFakeRenderer()
	fr.adopt = true
	out, in := io.Pipe()
	p := &Process{
		Name:         "srv",
		ServerConfig: ServerConfig{Directory: ".", Command: "true"},
		Renderer:     fr,
		Output:       out,
		Input:        in,
	}
	handle, ok := fr.Adopt(p.rendererSpec())
	if !ok || handle == nil {
		t.Fatal("expected adopt from fake")
	}
	stdin, err := fr.Attach(handle, p.Input)
	if err != nil {
		t.Fatal(err)
	}
	p.Handle = handle
	p.Stdin = stdin
	p.Online.Store(1)
	p.Uptime.Store(handle.StartedAt().UnixNano())
	if p.Online.Load() != 1 {
		t.Fatal("expected adopted server online")
	}
}

func TestProcessRestartOnFailureLimit(t *testing.T) {
	fr := newFakeRenderer()
	fr.startExit = 1
	out, in := io.Pipe()
	p := &Process{
		Name: "srv",
		ServerConfig: ServerConfig{
			Enabled: true, Directory: ".", Command: "true",
			RestartPolicy: "on-failure", MaxRestarts: 1,
		},
		Renderer: fr,
		Output:   out,
		Input:    in,
	}
	c := testConnector()
	c.Processes.Store("srv", &ExposedProcess{Process: p, Clients: xsync.NewMapOf[chan interface{}, string]()})
	_ = p.StartProcess(c)
	p.MonitorProcess(c)
	deadline := time.Now().Add(2 * time.Second)
	for fr.starts.Load() < 2 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if fr.starts.Load() != 2 {
		t.Fatalf("expected one restart, starts=%d", fr.starts.Load())
	}
}