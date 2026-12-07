//go:build !windows && !darwin

package main

import (
	"errors"
	"log"
)

var errUnsupportedPlatform = errors.New("OpenMouth mouse control requires Windows or macOS")

func newInputController() (inputController, error) {
	return nil, errUnsupportedPlatform
}

func showError(title, message string) { log.Printf("%s: %s", title, message) }
