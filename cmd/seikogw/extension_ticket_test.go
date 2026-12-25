package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yyy144250/seikogw/internal/brief"
	"github.com/yyy144250/seikogw/internal/extensions"
	"github.com/yyy144250/seikogw/internal/insight"
)

func TestExtensionTicket(t *testing.T) {
	t.Setenv("SEIKOGW_DB_PATH", filepath.Join(t.TempDir(), "requests.db"))
	db, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	journal := db.Journal()
	const private = "fake-private-model"
	const selected = "selected-private-id"
	journal.Record(insight.Event{ID: selected, At: 1, Status: 502, Session: private, Model: private, Failure: private, Upstream: private, Attempts: 1, Input: 800, Known: true})
	journal.Record(insight.Event{ID: "other-request", At: 2, Status: 401, Input: 123456, Known: true})
	journal.Close()

	d := new(Desktop)
	dir, err := filepath.Abs("../../examples/extensions/issue-report")
	if err != nil {
		t.Fatal(err)
	}
	m, err := extensions.Open(filepath.Join(t.TempDir(), "registry.json"))
	if err != nil {
		t.Fatal(err)
	}
	d.ext.registry = m
	t.Cleanup(d.ext.shutdown)
	p, err := m.Preview(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err = m.Register(dir, p.Digest); err != nil {
		t.Fatal(err)
	}
	deny := func(action, requestID string) {
		t.Helper()
		if text, err := d.ExtensionTicket(p.ID, action, requestID); err == nil || text != "" {
			t.Fatal("unexpected access", text, err)
		}
	}
	deny("ticket", selected)
	if err = m.Enable(p.ID, p.Digest, []string{}); err != nil {
		t.Fatal(err)
	}
	deny("ticket", selected)
	if err = m.Enable(p.ID, p.Digest, p.Permissions); err != nil {
		t.Fatal(err)
	}
	deny("other", selected)
	deny("ticket", "")
	deny("ticket", "absent")
	text, err := d.ExtensionTicket(p.ID, "ticket", selected)
	if err != nil {
		t.Fatal(err)
	}
	expected, err := d.AnalysisPreview(brief.Source{Kind: "request", ID: selected}, brief.Options{})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "issue.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if text != strings.Replace(string(raw), "{{evidence}}", expected.Text, 1) ||
		!strings.Contains(text, "502") || strings.Contains(text, private) || strings.Contains(text, selected) || strings.Contains(text, "123456") {
		t.Fatal(text)
	}
	if err = m.Enable(p.ID, p.Digest, []string{}); err != nil {
		t.Fatal(err)
	}
	deny("ticket", selected)
	if err = m.Enable(p.ID, p.Digest, p.Permissions); err != nil {
		t.Fatal(err)
	}
	if err = m.Disable(p.ID); err != nil {
		t.Fatal(err)
	}
	deny("ticket", selected)
	if err = m.Uninstall(p.ID); err != nil {
		t.Fatal(err)
	}
	deny("ticket", selected)
	d.ext.shutdown()
	deny("ticket", selected)
}
