package main

import (
	"strings"
	"testing"
)

func TestResolvePath(t *testing.T) {
	base := "/srv/mc"
	got, err := resolvePath(base, "plugins/world")
	if err != nil || !strings.HasSuffix(got, "plugins/world") {
		t.Fatalf("normal path: %q err=%v", got, err)
	}
	got, err = resolvePath(base, "/plugins")
	if err != nil || !strings.HasSuffix(got, "plugins") {
		t.Fatalf("absolute-style subpath should stay under base: %q err=%v", got, err)
	}
	_, err = resolvePath(base, "..", "etc", "passwd")
	if err == nil {
		t.Fatal("expected error for parent traversal")
	}
}