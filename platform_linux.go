package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const credentialsFile = "client.cred"
const keySaveError = "Не удалось сохранить ключи. Для шифрования нужен systemd-creds 259 или новее. Можно подключиться только до выхода."

// Keep both the plaintext and the encrypted result off the command line.
// The user-scoped helper binds credentials to the local account and machine.
func protect(in []byte, encrypt bool) ([]byte, error) {
	if len(in) == 0 || len(in) > 64*1024 {
		return nil, errors.New("неверный размер записи")
	}
	args := []string{"--user", "--no-ask-password", "--name=fusty-market-exbo"}
	if encrypt {
		args = append(args, "encrypt")
	} else {
		args = append(args, "--refuse-null", "decrypt")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/bin/systemd-creds", append(args, "-", "-")...)
	cmd.Stdin = bytes.NewReader(in)
	out, err := cmd.Output()
	if err != nil || len(out) == 0 {
		clear(out)
		return nil, errors.New("системное хранилище ключей недоступно")
	}
	// An older systemd may support encryption but lack the required decrypt
	// options. Verify the record before replacing the previous one.
	if encrypt {
		check, err := protect(out, false)
		defer clear(check)
		if err != nil || !bytes.Equal(check, in) {
			return nil, errors.New(keySaveError)
		}
	}
	return out, nil
}

func homeDir() string {
	data := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(data) {
		home, err := os.UserHomeDir()
		if err != nil || !filepath.IsAbs(home) {
			return ""
		}
		data = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(data, "FustyMarketAnalyzer")
}

func openUI(url string) {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return
	}
	cmd := exec.Command("xdg-open", url)
	if err := cmd.Start(); err != nil {
		message(appTitle, "Открой в браузере "+url)
		return
	}
	go func() {
		if cmd.Wait() != nil {
			message(appTitle, "Открой в браузере "+url)
		}
	}()
}

func message(title, text string) {
	fmt.Fprintln(os.Stderr, title, "·", text)
	if os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = exec.CommandContext(ctx, "notify-send", "--", title, text).Run()
	}
}
