//go:build desktop && darwin && cgo

package main

import "C"

// The AppKit callback must never wait for SQLite, Wails or the main window.
var menuRefresh = make(chan struct{}, 1)
var menuActions = make(chan int, 4)

//export seikoMenuEvent
func seikoMenuEvent(tag C.int) {
	if tag == 0 {
		select {
		case menuRefresh <- struct{}{}:
		default:
		}
		return
	}
	select {
	case menuActions <- int(tag):
	default:
	}
}
