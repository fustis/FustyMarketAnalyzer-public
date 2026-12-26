package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// All platforms ship the same release. The compiled Windows resource
// is tracked because a normal Windows build reuses it without windres.
func TestDesktopReleaseVersionsAgree(t *testing.T) {
	read := func(name string) []byte {
		t.Helper()
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	rc := string(read("assets/windows.rc"))
	manifest := read("assets/app.manifest")
	compiled := read("resource_windows_amd64.syso")
	numeric := strings.ReplaceAll(appVersion, ".", ",") + ",0"
	for _, key := range []string{"FileVersion", "ProductVersion"} {
		if !strings.Contains(rc, strings.ToUpper(key)+" "+numeric) || !strings.Contains(rc, "\""+key+"\", \""+appVersion+"\"") {
			t.Fatalf("assets/windows.rc has an outdated %s", key)
		}
	}
	var wide []byte
	for _, ch := range []byte(appVersion) {
		wide = append(wide, ch, 0)
	}
	if bytes.Count(compiled, wide) < 2 {
		t.Fatal("recompile the Windows version resource")
	}
	identity := []byte("version=\"" + appVersion + ".0\"")
	for _, file := range [][]byte{manifest, compiled} {
		if !bytes.Contains(file, identity) {
			t.Fatal("update and compile the Windows assembly manifest")
		}
	}
}
