//go:build desktop && cgo

package main

/*
#cgo pkg-config: gtk4 webkitgtk-6.0
#include <stdlib.h>
#include "window_linux.h"
*/
import "C"

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"unsafe"
)

// Set by the build script only for a locally installed WebKitGTK. Its
// separate network and rendering processes also need this library path.
var webkitLibDir string

func activateWindow() bool {
	return C.activate_market_window() != 0
}

//export marketNavigationComplete
func marketNavigationComplete() {
	lifecycle("navigation complete")
}

type windowSize struct {
	Width, Height int
	Maximized     bool
}

func runWindow(ctx context.Context, root, base string, minimized bool) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if webkitLibDir != "" {
		search := webkitLibDir
		if previous := os.Getenv("LD_LIBRARY_PATH"); previous != "" {
			search += ":" + previous
		}
		if err := os.Setenv("LD_LIBRARY_PATH", search); err != nil {
			return err
		}
	}
	path := filepath.Join(root, "window.json")
	var size windowSize
	data, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(data, &size) != nil ||
		size.Width < 360 || size.Width > 20000 || size.Height < 320 || size.Height > 16000 {
		size = windowSize{Width: 1320, Height: 860}
	}
	layout := C.WindowLayout{width: C.int(size.Width), height: C.int(size.Height)}
	if size.Maximized {
		layout.maximized = 1
	}
	var startMinimized C.gboolean
	if minimized {
		startMinimized = 1
	}
	url := C.CString(base + "/")
	title := C.CString(appTitle)
	profile := C.CString(filepath.Join(root, "WebKit"))
	defer C.free(unsafe.Pointer(url))
	defer C.free(unsafe.Pointer(title))
	defer C.free(unsafe.Pointer(profile))

	stop := C.g_cancellable_new()
	completed := make(chan struct{})
	unregister := context.AfterFunc(ctx, func() {
		C.g_cancellable_cancel(stop)
		close(completed)
	})
	ok := C.run_market_window(url, title, profile, startMinimized, &layout, stop)
	if !unregister() {
		<-completed
	}
	C.g_object_unref(C.gpointer(unsafe.Pointer(stop)))
	if layout.closed != 0 {
		lifecycle("window closed")
		size = windowSize{int(layout.width), int(layout.height), layout.maximized != 0}
		data, _ = json.Marshal(size)
		_ = os.WriteFile(path, data, 0600)
	}
	if ok == 0 {
		return errors.New("не удалось открыть окно WebKitGTK")
	}
	return nil
}
