package main

import (
	"path/filepath"
	"testing"
)

func TestDataHome(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	for _, value := range []string{"", "relative"} {
		t.Setenv("XDG_DATA_HOME", value)
		if homeDir() != filepath.Join(dir, ".local", "share", "FustyMarketAnalyzer") {
			t.Fatalf("unexpected fallback directory: %q", homeDir())
		}
	}
	t.Setenv("HOME", "")
	if homeDir() != "" {
		t.Fatal("relative data home must not place data in the working directory")
	}
	t.Setenv("XDG_DATA_HOME", dir)
	if homeDir() != filepath.Join(dir, "FustyMarketAnalyzer") {
		t.Fatalf("XDG_DATA_HOME ignored: %q", homeDir())
	}
}
