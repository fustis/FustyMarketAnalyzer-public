//go:build windows

package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"github.com/lxn/win"
	"github.com/wailsapp/go-webview2/pkg/edge"
	"github.com/wailsapp/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
)

const appClass = "FustyMarketAnalyzer.STALZONE.Main"
const bringToFront = win.WM_APP + 37

func utf16(s string) *uint16 { v, _ := windows.UTF16PtrFromString(s); return v }

func activateWindow() bool {
	h := win.FindWindow(utf16(appClass), nil)
	if h == 0 {
		return false
	}
	if win.IsIconic(h) {
		win.ShowWindow(h, win.SW_RESTORE)
	}
	win.SetForegroundWindow(h)
	win.PostMessage(h, bringToFront, 0, 0)
	return true
}

type desktop struct {
	browser *edge.Chromium
	ready   bool
	layout  string
}
type geometry struct {
	Left, Top, Width, Height int32
	Maximized                bool
}

func initialBounds(file string) geometry {
	work := win.RECT{Right: win.GetSystemMetrics(win.SM_CXSCREEN), Bottom: win.GetSystemMetrics(win.SM_CYSCREEN)}
	// SPI_GETWORKAREA excludes the taskbar from the initial window.
	win.SystemParametersInfo(0x0030, 0, unsafe.Pointer(&work), 0)
	dc := win.GetDC(0)
	dpi := max(int32(96), win.GetDeviceCaps(dc, win.LOGPIXELSX))
	win.ReleaseDC(0, dc)
	aw, ah := work.Right-work.Left, work.Bottom-work.Top
	w, h := min(1500*dpi/96, aw*94/100), min(995*dpi/96, ah*95/100)
	g := geometry{work.Left + (aw-w)/2, work.Top + (ah-h)/2, w, h, false}
	var prev geometry
	if data, e := os.ReadFile(file); e == nil && json.Unmarshal(data, &prev) == nil &&
		prev.Width >= 500 && prev.Width <= 20000 && prev.Height >= 380 && prev.Height <= 16000 {
		// WINDOWPLACEMENT restores a window to a connected monitor if the previous
		// monitor was unplugged while the program was closed.
		return prev
	}
	return g
}
func (d *desktop) savePosition(h win.HWND) {
	var p win.WINDOWPLACEMENT
	p.Length = uint32(unsafe.Sizeof(p))
	if !win.GetWindowPlacement(h, &p) {
		return
	}
	b := p.RcNormalPosition
	g := geometry{b.Left, b.Top, b.Right - b.Left, b.Bottom - b.Top, p.ShowCmd == win.SW_SHOWMAXIMIZED || p.Flags&2 != 0}
	if g.Width < 500 || g.Height < 380 {
		return
	}
	encoded, _ := json.Marshal(g)
	_ = os.WriteFile(d.layout, encoded, 0600)
}
func (d *desktop) windowProc(h win.HWND, msg uint32, w, l uintptr) uintptr {
	switch msg {
	case win.WM_SIZE:
		if d.ready {
			const sizeMinimized = 1
			if w == sizeMinimized {
				_ = d.browser.Hide()
			} else {
				_ = d.browser.Show()
				d.browser.Resize()
			}
		}
	case win.WM_MOVE, win.WM_MOVING:
		if d.ready {
			_ = d.browser.NotifyParentWindowPositionChanged()
		}
	case win.WM_SETFOCUS:
		if d.ready && !win.IsIconic(h) {
			d.browser.Focus()
		}
	case bringToFront:
		if win.IsIconic(h) {
			win.ShowWindow(h, win.SW_RESTORE)
		}
		win.SetForegroundWindow(h)
		return 0
	case win.WM_CLOSE:
		lifecycle("window closed")
		d.savePosition(h)
		if d.ready {
			d.ready = false
			d.browser.ShuttingDown()
			_ = d.browser.Hide()
		}
		win.DestroyWindow(h)
		return 0
	case win.WM_DESTROY:
		win.PostQuitMessage(0)
		return 0
	}
	return win.DefWindowProc(h, msg, w, l)
}

// Run on the main OS thread. The WebView2 package initializes its COM apartment
// on that thread. No application methods or secrets are bound to JavaScript.
func runWindow(ctx context.Context, root, base string, minimized bool) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if v, e := webviewloader.GetAvailableCoreWebView2BrowserVersionString(""); e != nil || v == "" {
		return errors.New("не найден Microsoft Edge WebView2")
	}
	view := edge.NewChromium()
	d := &desktop{browser: view, layout: filepath.Join(root, "window.json")}
	view.DataPath = filepath.Join(root, "WebView")
	view.SetErrorCallback(func(error) {
		lifecycle("window error")
		message(appTitle, "Не удалось открыть окно WebView2. Запусти приложение с параметром -browser для открытия в браузере.")
	})
	instance := win.GetModuleHandle(nil)
	cls := win.WNDCLASSEX{LpszClassName: utf16(appClass), LpfnWndProc: windows.NewCallback(d.windowProc), HInstance: instance,
		HCursor: win.LoadCursor(0, win.MAKEINTRESOURCE(win.IDC_ARROW)), HIcon: win.LoadIcon(instance, win.MAKEINTRESOURCE(1)),
		HbrBackground: win.HBRUSH(win.GetStockObject(win.BLACK_BRUSH))}
	cls.CbSize = uint32(unsafe.Sizeof(cls))
	if win.RegisterClassEx(&cls) == 0 {
		return errors.New("не удалось зарегистрировать окно")
	}
	g := initialBounds(d.layout)
	h := win.CreateWindowEx(0, cls.LpszClassName, utf16(appTitle), win.WS_OVERLAPPEDWINDOW|win.WS_CLIPCHILDREN, g.Left, g.Top, g.Width, g.Height, 0, 0, instance, nil)
	if h == 0 {
		return errors.New("не удалось создать окно")
	}
	dark := int32(1)
	attr := windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	if attr.Find() == nil {
		_, _, _ = attr.Call(uintptr(h), 20, uintptr(unsafe.Pointer(&dark)), unsafe.Sizeof(dark))
	}
	if !view.Embed(uintptr(h)) {
		win.DestroyWindow(h)
		return errors.New("не удалось запустить WebView2")
	}
	if settings, e := view.GetSettings(); e == nil {
		_ = settings.PutAreDefaultContextMenusEnabled(false)
		_ = settings.PutAreDevToolsEnabled(false)
		_ = settings.PutIsStatusBarEnabled(false)
		_ = settings.PutAreHostObjectsAllowed(false)
		_ = settings.PutIsWebMessageEnabled(false)
	}
	_ = view.PutIsGeneralAutofillEnabled(false)
	_ = view.PutIsPasswordAutosaveEnabled(false)
	_ = view.AllowExternalDrag(false)
	_ = view.PutIsSwipeNavigationEnabled(false)
	view.SetGlobalPermission(edge.CoreWebView2PermissionStateDeny)
	view.SetBackgroundColour(14, 16, 19, 255)
	if c := view.GetController().GetICoreWebView2Controller3(); c != nil {
		_ = c.PutShouldDetectMonitorScaleChanges(true)
	}
	view.WebResourceRequestedCallback = func(r *edge.ICoreWebView2WebResourceRequest, args *edge.ICoreWebView2WebResourceRequestedEventArgs) {
		href, err := r.GetUri()
		if err == nil && strings.HasPrefix(href, base+"/") {
			return
		}
		res, e := view.Environment().CreateWebResourceResponse([]byte("Local access only."), 403, "Forbidden", "Content-Type: text/plain")
		if e == nil {
			defer res.Release()
			_ = args.PutResponse(res)
		}
	}
	view.AddWebResourceRequestedFilter("*", edge.COREWEBVIEW2_WEB_RESOURCE_CONTEXT_DOCUMENT)
	view.NavigationCompletedCallback = func(_ *edge.ICoreWebView2, _ *edge.ICoreWebView2NavigationCompletedEventArgs) {
		lifecycle("navigation complete")
	}
	view.ProcessFailedCallback = func(_ *edge.ICoreWebView2, _ *edge.ICoreWebView2ProcessFailedEventArgs) {
		lifecycle("WebView process error")
	}
	view.Navigate(base + "/")
	d.ready = true
	var place win.WINDOWPLACEMENT
	place.Length = uint32(unsafe.Sizeof(place))
	place.RcNormalPosition = win.RECT{Left: g.Left, Top: g.Top, Right: g.Left + g.Width, Bottom: g.Top + g.Height}
	place.ShowCmd = win.SW_SHOWNORMAL
	if g.Maximized {
		place.ShowCmd = win.SW_SHOWMAXIMIZED
	}
	if minimized {
		place.ShowCmd = win.SW_SHOWMINNOACTIVE
	}
	win.SetWindowPlacement(h, &place)
	win.ShowWindow(h, int32(place.ShowCmd))
	win.UpdateWindow(h)
	if !minimized {
		view.Resize()
		_ = view.Show()
	}
	stop := context.AfterFunc(ctx, func() { win.PostMessage(h, win.WM_CLOSE, 0, 0) })
	defer stop()
	var msg win.MSG
	for win.GetMessage(&msg, 0, 0, 0) > 0 {
		win.TranslateMessage(&msg)
		win.DispatchMessage(&msg)
	}
	runtime.KeepAlive(view)
	return nil
}
