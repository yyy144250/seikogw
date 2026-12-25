package extensions

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/yyy144250/seikogw/internal/localfile"
)

const builtinUsage = "seikogw.usage-insights"
const builtinTicket = "seikogw.issue-report"
const builtinScript = "usage-insights/dist/assets/app-ak3c9.js"

func bundledExamples() fstest.MapFS {
	return fstest.MapFS{
		"usage-insights/" + ManifestFile:          {Data: []byte(strings.Replace(goodManifest, "example.usage-insights", builtinUsage, 1))},
		"usage-insights/dist/index.html":          {Data: []byte(goodHTML)},
		builtinScript:                             {Data: []byte("export const builtin = true")},
		"usage-insights/dist/assets/app-B3_7.css": {Data: []byte("body{}")},
		"issue-report/" + ManifestFile:            {Data: []byte(strings.Replace(actionManifest, "example.issue", builtinTicket, 1))},
		"issue-report/issue.md":                   {Data: []byte("issue {{evidence}}")},
	}
}

func openBundled(t *testing.T, file string, bundles fstest.MapFS) *Manager {
	t.Helper()
	m, err := OpenWithBuiltins(file, bundles)
	must(t, err)
	t.Cleanup(m.Close)
	return m
}

func TestBuiltinOptInAndRevocation(t *testing.T) {
	file := managerFile(t)
	m := openBundled(t, file, bundledExamples())
	list := m.List()
	if len(list) != 2 || list[0].ID != builtinTicket || list[1].ID != builtinUsage {
		t.Fatal(list)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("discovery should not write to the registry")
	}
	for _, item := range list {
		if !item.Builtin || item.Directory != "" || item.State != Disabled || len(item.Grants) != 0 {
			t.Fatal(item)
		}
		if !errors.Is(m.Uninstall(item.ID), errBuiltin) || !errors.Is(m.Reload(item.ID), errBuiltin) {
			t.Fatal("builtin treated as local")
		}
		if !errors.Is(m.Enable(item.ID, item.Digest, nil), errPermission) || !errors.Is(m.Enable(item.ID, "old", item.Permissions), errChanged) {
			t.Fatal("missing consent or stale content")
		}
	}
	if _, err := m.Start(builtinUsage, "overview"); !errors.Is(err, errInactive) {
		t.Fatal(err)
	}
	if _, err := m.Action(builtinTicket, "issue"); !errors.Is(err, errInactive) {
		t.Fatal(err)
	}
	must(t, m.Enable(builtinTicket, list[0].Digest, []string{RequestSelected}))
	must(t, m.Enable(builtinUsage, list[1].Digest, []string{UsageSummary}))
	m.Close()
	m = openBundled(t, file, bundledExamples())
	template, err := m.Action(builtinTicket, "issue")
	if err != nil || template != "issue {{evidence}}" {
		t.Fatal(template, err)
	}
	inst := start(t, m, builtinUsage)
	if !m.Allowed(inst.Token, UsageSummary) || m.Allowed(inst.Token, UsageCost) || inst.CSS != "body{}" || inst.JS != "export const builtin = true" {
		t.Fatal("bad page or restored grants")
	}
	raw, err := os.ReadFile(file)
	must(t, err)
	if strings.Contains(string(raw), "directory") || strings.Contains(string(raw), inst.JS) || strings.Contains(string(raw), template) {
		t.Fatal("embedded data persisted")
	}
	must(t, m.Disable(builtinUsage))
	if m.Allowed(inst.Token, "") {
		t.Fatal("old page retained access")
	}
	must(t, m.Enable(builtinUsage, list[1].Digest, list[1].Permissions))
	if i := start(t, m, builtinUsage); !m.Allowed(i.Token, UsageCost) {
		t.Fatal("explicit amount approval not honored")
	}
	must(t, m.Disable(builtinUsage))
	must(t, m.Disable(builtinTicket))
	m.Close()
	for _, v := range openBundled(t, file, bundledExamples()).List() {
		if v.State != Disabled || len(v.Grants) != 0 {
			t.Fatal("revoked approval restored")
		}
	}
}

func TestBuiltinChangeInvalidatesOnlyAffectedGrants(t *testing.T) {
	for _, tc := range []struct {
		name, state string
		update      func(fstest.MapFS)
	}{
		{"code", Disabled, func(f fstest.MapFS) { f[builtinScript].Data = []byte("changed") }},
		{"id", Failed, func(f fstest.MapFS) { f["usage-insights/"+ManifestFile].Data = []byte(goodManifest) }},
		{"missing", Failed, func(f fstest.MapFS) { delete(f, builtinScript) }},
		{"oversize", Failed, func(f fstest.MapFS) { f[builtinScript].Data = make([]byte, maxScript+1) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file, bundles := managerFile(t), bundledExamples()
			m := openBundled(t, file, bundles)
			for _, item := range m.List() {
				must(t, m.Enable(item.ID, item.Digest, item.Permissions))
			}
			tc.update(bundles)
			if inst := start(t, m, builtinUsage); inst.JS != "export const builtin = true" {
				t.Fatal("running snapshot changed")
			}
			m.Close()
			m = openBundled(t, file, bundles)
			items := m.List()
			if items[1].State != tc.state || items[1].Detail == "" || len(items[1].Grants) != 0 || items[0].State != Active {
				t.Fatal(items)
			}
			m.Close()
			if items = openBundled(t, file, bundledExamples()).List(); items[1].State != Disabled || items[0].State != Active {
				t.Fatal("downgrade restored stale grants", items)
			}
		})
	}
}

func TestBuiltinAndLocalGrantsCannotMix(t *testing.T) {
	file := managerFile(t)
	local := openManager(t, file)
	p := register(t, local, makePage(t))
	must(t, local.Enable(p.ID, p.Digest, p.Permissions))
	local.Close()
	m := openBundled(t, file, bundledExamples())
	list := m.List()
	if len(list) != 3 || list[2].Builtin || list[2].State != Active || list[1].State != Disabled {
		t.Fatal(list)
	}
	dir := makePage(t)
	put(t, dir, ManifestFile, strings.Replace(goodManifest, "example.usage-insights", builtinUsage, 1))
	if _, err := m.Preview(dir); err == nil {
		t.Fatal("local project can impersonate an embedded extension")
	}
	m.Close()

	// 模拟旧版曾登记和授权了同 ID 的本地扩展，即使摘要相同也不得继承。
	var reg registry
	must(t, localfile.Read(file, &reg))
	reg.Entries = append(reg.Entries, registration{ID: builtinUsage, Name: "本地应用", Directory: dir, Enabled: true, Digest: list[1].Digest, Grants: list[1].Permissions})
	must(t, localfile.Write(file, reg))
	m = openBundled(t, file, bundledExamples())
	if list = m.List(); len(list) != 3 || list[1].State != Disabled || !list[1].Builtin || list[2].State != Active {
		t.Fatal(list)
	}
	must(t, m.Enable(builtinUsage, list[1].Digest, []string{UsageSummary}))
	m.Close()
	reg = registry{}
	must(t, localfile.Read(file, &reg))
	if len(reg.Entries) != 2 || reg.Entries[1].Enabled || reg.Entries[1].Directory != dir || len(reg.Entries[1].Grants) != 0 {
		t.Fatal("lost local registration or granted implicit access", reg)
	}
}

func TestBuiltinDoesNotConsumeLocalLimit(t *testing.T) {
	file, dir := managerFile(t), makePage(t)
	m := openBundled(t, file, bundledExamples())
	for n := range maxExtensions {
		put(t, dir, ManifestFile, strings.Replace(goodManifest, "example.usage-insights", fmt.Sprintf("local.%d", n), 1))
		register(t, m, dir)
	}
	if _, err := m.Preview(makePage(t)); err == nil {
		t.Fatal("local limit not enforced")
	}
	m.Close()
	if n := len(openBundled(t, file, bundledExamples()).List()); n != maxExtensions+2 {
		t.Fatal(n)
	}
}
