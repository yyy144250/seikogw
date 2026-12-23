package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// A task command can be used from several terminals. One private directory
// per invocation keeps their lifetimes independent. No terminal output is read.
type ProcessView struct {
	Running, Approval, Exited, Failed, Unknown int
}

func monitoredScript(dir, access, body string) []byte {
	return []byte(`#!/bin/sh
set -eu
key=$(cat ` + quote(access) + `)
session=$(mktemp -d ` + quote(filepath.Join(dir, "session-")) + `"$$-XXXXXXXX")
export SEIKOGW_APPROVAL_MARKER="$session/approval"
finish() {
  status=$?
  trap - EXIT
  if [ -d "$session" ]; then
    : > "$session/exit-$status" || true
  fi
  exit "$status"
}
trap finish EXIT
(
` + body + `
)
`)
}

func processView(dir string) ProcessView {
	var v ProcessView
	entries, e := os.ReadDir(dir)
	if e != nil {
		v.Unknown++
		return v
	}
	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasPrefix(entry.Name(), "session-") {
			continue
		}
		parts := strings.SplitN(entry.Name(), "-", 3)
		pid, e := strconv.Atoi(parts[1])
		if e != nil || pid < 1 || len(parts) != 3 {
			v.Unknown++
			continue
		}
		path := filepath.Join(dir, entry.Name())
		files, e := os.ReadDir(path)
		if e != nil {
			v.Unknown++
			continue
		}
		approval, done := false, false
		for _, f := range files {
			if !f.Type().IsRegular() {
				continue
			}
			if f.Name() == "approval" {
				approval = true
			}
			if code, ok := strings.CutPrefix(f.Name(), "exit-"); ok {
				if code == "0" {
					v.Exited++
				} else {
					v.Failed++
				}
				done = true
				break
			}
		}
		if done {
			continue
		}
		proc, e := os.FindProcess(pid)
		if e != nil {
			v.Unknown++
			continue
		}
		e = proc.Signal(syscall.Signal(0))
		proc.Release()
		if e != nil {
			v.Unknown++
		} else if approval {
			v.Approval++
		} else {
			v.Running++
		}
	}
	return v
}
