//go:build linux || darwin || freebsd

package app

import (
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/eugenioenko/ttt/internal/config"
)

func TestLSPLinesSkipsFIFO(t *testing.T) {
	config.OverrideConfigDir = t.TempDir()
	t.Cleanup(func() { config.OverrideConfigDir = "" })
	a := buildTestApp(t, config.DefaultSettings())
	t.Cleanup(a.CloseTasks)

	pipe := filepath.Join(t.TempDir(), "pipe")
	if err := syscall.Mkfifo(pipe, 0o644); err != nil {
		t.Fatal(err)
	}

	done := make(chan []string, 1)
	go func() { done <- a.lspLines(pipe) }()
	select {
	case lines := <-done:
		if lines != nil {
			t.Fatalf("lines = %q, want nil", lines)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("lspLines blocked reading a FIFO")
	}
}
