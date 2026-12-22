//go:build !desktop || !cgo

package main

import (
	"context"
	"errors"
)

func activateWindow() bool { return false }

func runWindow(context.Context, string, string, bool) error {
	return errors.New("сборка для браузера")
}
