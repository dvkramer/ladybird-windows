//go:build !windows

package main

import (
	"fmt"
	"os"
)

func acquire() (func(), error) { return func() {}, nil }
func reportError(msg string)   { fmt.Fprintln(os.Stderr, msg) }

func replaceFile(from, to string) error { return os.Rename(from, to) }
