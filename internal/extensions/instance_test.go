package extensions

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
)

func start(t *testing.T, m *Manager, id string) Instance {
	t.Helper()
	inst, err := m.Start(id, "overview")
	if err != nil || inst.Token == "" || inst.Manifest.ID != id {
		t.Fatal(err)
	}
	return inst
}
func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestStrictGrants(t *testing.T) {
	m := openManager(t, managerFile(t))
	p := register(t, m, makePage(t))
	if _, err := m.Start(p.ID, "overview"); !errors.Is(err, errInactive) {
		t.Fatal(err)
	}
	for _, grants := range [][]string{{UsageCost}, {RequestSelected}, {"unknown"}, {UsageSummary, UsageSummary}} {
		if err := m.Enable(p.ID, p.Digest, grants); !errors.Is(err, errPermission) {
			t.Fatal(grants, err)
		}
	}
	must(t, m.Enable(p.ID, p.Digest, nil))
	inst := start(t, m, p.ID)
	if !m.Allowed(inst.Token, "") || m.Allowed(inst.Token, UsageSummary) || m.Allowed(inst.Token, "unknown") {
		t.Fatal("denied grants escaped")
	}
	if _, err := m.Start(p.ID, "other"); !errors.Is(err, errPageMissing) {
		t.Fatal(err)
	}
	if m.Allowed(p.ID, "") || m.Allowed(p.Digest, "") || m.Allowed("", "") {
		t.Fatal("identity not bound")
	}
	old := m.Context(inst.Token)
	must(t, m.Enable(p.ID, p.Digest, []string{UsageSummary}))
	if m.Allowed(inst.Token, "") || old.Err() != context.Canceled {
		t.Fatal("old instance survived approval")
	}
	one := start(t, m, p.ID)
	two := start(t, m, p.ID)
	one.Grants[0] = UsageCost
	if !m.Allowed(one.Token, UsageSummary) || m.Allowed(one.Token, UsageCost) {
		t.Fatal("grant mutation")
	}
	m.Stop(one.Token)
	m.Stop(one.Token)
	if m.Allowed(one.Token, "") || !m.Allowed(two.Token, UsageSummary) {
		t.Fatal("wrong instance revoked")
	}
	m.Close()
	if m.Allowed(two.Token, "") || m.Context(two.Token).Err() != context.Canceled {
		t.Fatal("closed host")
	}
}

func TestScopedTemplates(t *testing.T) {
	dir := makePage(t)
	manifest := strings.Replace(goodManifest, `"usage:read-cost"`, `"request:read-selected"`, 1)
	manifest = strings.Replace(manifest, `"pages":`, `"actions":[{"id":"issue","title":"工单","location":"request.detail","template":"issue.md"}],"pages":`, 1)
	put(t, dir, ManifestFile, manifest)
	put(t, dir, "issue.md", "ticket {{evidence}}")
	m := openManager(t, managerFile(t))
	p := register(t, m, dir)
	must(t, m.Enable(p.ID, p.Digest, []string{UsageSummary}))
	if _, err := m.Action(p.ID, "issue"); !errors.Is(err, errPermission) {
		t.Fatal(err)
	}
	must(t, m.Enable(p.ID, p.Digest, p.Permissions))
	inst := start(t, m, p.ID)
	if len(inst.Grants) != 1 || m.Allowed(inst.Token, RequestSelected) {
		t.Fatal("action grant leaked to page")
	}
	put(t, dir, "issue.md", "external changes {{evidence}}")
	if tmpl, err := m.Action(p.ID, "issue"); err != nil || tmpl != "ticket {{evidence}}" {
		t.Fatal(err, tmpl)
	}
	must(t, m.Reload(p.ID))
	if _, err := m.Action(p.ID, "issue"); !errors.Is(err, errInactive) {
		t.Fatal(err)
	}
}

func TestInstanceLifecycle(t *testing.T) {
	file := managerFile(t)
	m := openManager(t, file)
	a, b := makePage(t), makePage(t)
	put(t, b, ManifestFile, strings.Replace(goodManifest, "example.usage-insights", "another", 1))
	pa, pb := register(t, m, a), register(t, m, b)
	must(t, m.Enable(pa.ID, pa.Digest, pa.Permissions))
	must(t, m.Enable(pb.ID, pb.Digest, []string{UsageSummary}))
	ia, ib := start(t, m, pa.ID), start(t, m, pb.ID)
	if m.Allowed(ib.Token, UsageCost) || !m.Allowed(ia.Token, UsageCost) {
		t.Fatal("cross-extension permissions")
	}
	if raw, err := os.ReadFile(file); err != nil || strings.Contains(string(raw), ia.Token) || strings.Contains(string(raw), ia.JS) {
		t.Fatal("instance material persisted")
	}
	must(t, m.Reload(pa.ID))
	if m.Allowed(ia.Token, "") || !m.Allowed(ib.Token, UsageSummary) {
		t.Fatal("unchanged reload must revoke only previous instance")
	}
	ia = start(t, m, pa.ID)
	must(t, m.Disable(pa.ID))
	if m.Allowed(ia.Token, "") {
		t.Fatal("disabled instance")
	}
	must(t, m.Uninstall(pb.ID))
	if m.Allowed(ib.Token, "") {
		t.Fatal("uninstalled instance")
	}
}

func TestChangeOnRestart(t *testing.T) {
	file, dir := managerFile(t), makePage(t)
	m := openManager(t, file)
	p := register(t, m, dir)
	must(t, m.Enable(p.ID, p.Digest, p.Permissions))
	m.Close()
	put(t, dir, "dist/assets/app-ak3c9.js", "new")
	m = openManager(t, file)
	if m.List()[0].State != Disabled {
		t.Fatal("unreviewed content")
	}
	m.Close()
	put(t, dir, "dist/assets/app-ak3c9.js", "export const sample = true")
	m = openManager(t, file)
	if m.List()[0].State != Disabled {
		t.Fatal("revoked grants restored")
	}
}

func TestConcurrentRevocation(t *testing.T) {
	m := openManager(t, managerFile(t))
	p := register(t, m, makePage(t))
	must(t, m.Enable(p.ID, p.Digest, p.Permissions))
	var wg sync.WaitGroup
	for range 8 {
		inst := start(t, m, p.ID)
		ctx := m.Context(inst.Token)
		wg.Go(func() {
			m.Allowed(inst.Token, UsageSummary)
			<-ctx.Done()
			if m.Allowed(inst.Token, "") {
				t.Error("revocation lost")
			}
		})
	}
	must(t, m.Disable(p.ID))
	wg.Wait()
}
