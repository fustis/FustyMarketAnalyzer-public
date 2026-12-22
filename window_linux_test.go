//go:build desktoptest && desktop && cgo

package main

import (
	"os"
	"testing"
)

func TestWindowLifecycle(t *testing.T) {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Skip("run inside a graphical session or a headless Wayland compositor")
	}
	windowLifecycle(t, false)
}
