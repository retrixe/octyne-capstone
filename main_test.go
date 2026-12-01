package main

import (
	"io"
	"log"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	info = log.New(io.Discard, "[Octyne] ", 0)
	os.Exit(m.Run())
}