//go:build !windows

package main

import (
	"errors"
	"log"
)

var errWindowsOnly = errors.New("OpenMouth mouse control requires Windows")

func newInputController() (inputController, error) {
	return nil, errWindowsOnly
}

func showError(title, message string) { log.Printf("%s: %s", title, message) }
