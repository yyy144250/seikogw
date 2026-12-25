//go:build desktop && darwin && production

package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/yyy144250/seikogw/frontend"
	"github.com/yyy144250/seikogw/internal/extensions"
	"github.com/yyy144250/seikogw/internal/insight"
)

// Exercise the actual embedded production resources without a directory picker.
func TestBuiltinExtensions(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SEIKOGW_DB_PATH", filepath.Join(dir, "requests.db"))
	db, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	j := db.Journal()
	j.Record(insight.Event{ID: "private-id", Model: "private-model", Status: 502, At: 1})
	j.Close()
	db.Close()

	m, err := extensions.OpenWithBuiltins(filepath.Join(dir, "settings.json"), frontend.BuiltinExtensions)
	if err != nil {
		t.Fatal(err)
	}
	d := new(Desktop)
	d.ext.registry = m
	defer d.ext.shutdown()
	const usage, ticket = "seikogw.usage-insights", "seikogw.issue-report"
	grants := map[string]string{usage: extensions.UsageSummary, ticket: extensions.RequestSelected}
	for _, item := range m.List() {
		if !item.Builtin || item.Directory != "" || item.State != extensions.Disabled {
			t.Fatal(item.ID, item.State, item.Detail)
		}
		if err := d.EnableExtension(item.ID, item.Digest, []string{grants[item.ID]}); err != nil {
			t.Fatal(err)
		}
	}
	page, err := m.Start(usage, "overview")
	if err != nil || page.JS == "" || page.CSS == "" || !m.Allowed(page.Token, extensions.UsageSummary) || m.Allowed(page.Token, extensions.UsageCost) {
		t.Fatal("missing bundled page or unexpected access", err)
	}
	s, err := d.ExtensionTicket(ticket, "ticket", "private-id")
	if err != nil || !strings.Contains(s, "502") || strings.Contains(s, "private-") {
		t.Fatal("invalid bundled ticket", err)
	}
}
