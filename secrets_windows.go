//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const credentialsFile = "client.dpapi"
const keySaveError = "Windows не удалось сохранить ключи"

func protect(in []byte, encrypt bool) ([]byte, error) {
	if len(in) == 0 {
		return nil, fmt.Errorf("пустая запись")
	}
	raw := windows.DataBlob{Size: uint32(len(in)), Data: &in[0]}
	var out windows.DataBlob
	var err error
	if encrypt {
		err = windows.CryptProtectData(&raw, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	} else {
		err = windows.CryptUnprotectData(&raw, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	}
	if err != nil {
		return nil, err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	mem := unsafe.Slice(out.Data, int(out.Size))
	result := append([]byte(nil), mem...)
	clear(mem)
	return result, nil
}
func homeDir() string { return filepath.Join(os.Getenv("LOCALAPPDATA"), "FustyMarketAnalyzer") }
func openUI(url string) {
	p := exec.Command(filepath.Join(os.Getenv("SYSTEMROOT"), "System32", "rundll32.exe"), "url.dll,FileProtocolHandler", url)
	p.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if p.Start() == nil {
		go p.Wait()
	}
}
func message(title, text string) {
	t, _ := windows.UTF16PtrFromString(title)
	m, _ := windows.UTF16PtrFromString(text)
	_, _ = windows.MessageBox(0, m, t, windows.MB_OK|windows.MB_ICONERROR)
}
