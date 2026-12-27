package main

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

// Replay desktop startup on an unconfigured local profile and the independently
// dispatched React queries. Never access the real home, account or database.
func TestConcurrentFirstLaunch(t *testing.T) {
	home := t.TempDir()
	t.Setenv("SEIKOGW_DB_PATH", filepath.Join(home, "data", "seikogw.db"))
	t.Setenv("HOME", home)
	t.Setenv("CODEX_HOME", filepath.Join(home, ".codex"))
	d := new(Desktop)
	for _, fn := range []func() error{d.restoreLinks, d.resumeService, d.restoreSharing} {
		if err := fn(); err != nil {
			t.Fatal(err)
		}
	}
	d.syncToday(time.Now())
	start := make(chan struct{})
	jobs := []struct {
		name string
		fn   func() error
	}{
		{"State", func() error { _, err := d.State(); return err }},
		{"Directory", func() error { _, err := d.Directory(); return err }},
		{"HomeActivity", func() error { _, err := d.HomeActivity(0, 0); return err }},
	}
	result := make(chan error, len(jobs))
	for _, job := range jobs {
		go func() {
			<-start
			err := job.fn()
			if err != nil {
				err = fmt.Errorf("%s: %w", job.name, err)
			}
			result <- err
		}()
	}
	close(start)
	for range jobs {
		if err := <-result; err != nil {
			t.Error(err)
		}
	}
}
