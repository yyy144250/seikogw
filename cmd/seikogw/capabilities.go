package main

import "slices"

// Protocols are available gateway entry points. Model/tool support is checked separately.
type LauncherSpec struct{ ID, Name, Protocol string }

var launcherSpecs = []LauncherSpec{
	{"codex", "Codex CLI", "responses"},
	{"claude", "Claude Code", "messages"},
}

func (d *Desktop) protocols() []string {
	if d.planID != "" {
		return []string{"responses", "chat"}
	}
	return []string{"responses", "messages", "chat"}
}

func (d *Desktop) supportsLauncher(id string) bool {
	for _, spec := range launcherSpecs {
		if spec.ID == id {
			return slices.Contains(d.protocols(), spec.Protocol)
		}
	}
	return false
}
