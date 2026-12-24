package main

import (
	"testing"

	"github.com/yyy144250/seikogw/internal/doctor"
	"github.com/yyy144250/seikogw/internal/server"
)

func TestOffline(t *testing.T) {
	checks := doctor.Run(server.NewIsolated)
	if len(checks) != 6 {
		t.Fatal(checks)
	}
	for _, v := range checks {
		if !v.Passed {
			t.Error(v.ID, v.Hint)
		}
	}
}
