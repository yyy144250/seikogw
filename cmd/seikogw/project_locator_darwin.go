package main

import (
	"fmt"
	"os"
	"syscall"
)

// Keep the identity on same-volume moves and distinguish a fresh checkout
// at a reused path. These filesystem values are never persisted in the clear.
func projectLocator(path string, info os.FileInfo) string {
	if s, ok := info.Sys().(*syscall.Stat_t); ok && s.Birthtimespec.Sec > 0 {
		return fmt.Sprintf("darwin:%d:%d:%d:%d", s.Dev, s.Ino, s.Birthtimespec.Sec, s.Birthtimespec.Nsec)
	}
	return "path:" + path
}
