//go:build windows && desktoptest

package main

import (
	"runtime"
	"testing"

	"golang.org/x/sys/windows"
)

func TestWindowLifecycle(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if e := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); e != nil && e != windows.Errno(1) {
		t.Fatal(e)
	}
	defer windows.CoUninitialize()
	windowLifecycle(t, true)
}
