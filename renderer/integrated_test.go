package renderer

import (
	"io"
	"os"
	"testing"
	"time"
)

func TestIntegratedRendererStartAndStats(t *testing.T) {
	r := &IntegratedRenderer{}
	spec := Spec{Name: "t", Directory: os.TempDir(), Command: "sleep 2"}
	h, err := r.Start(spec)
	if err != nil {
		t.Fatal(err)
	}
	pr, pw := io.Pipe()
	stdin, err := r.Attach(h, pw)
	if err != nil {
		t.Fatal(err)
	}
	if stdin == nil {
		t.Fatal("expected stdin")
	}
	stats, err := r.Stats(h)
	if err != nil {
		t.Fatal(err)
	}
	_ = stats
	_ = pr
	if err := r.Stop(h); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		_, _ = h.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("wait timed out")
	}
	stdin.Close()
}