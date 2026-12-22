package catalog

import "testing"

func TestIdentities(t *testing.T) {
	s := Source{Provider: 1, Key: 3, Label: "a"}
	a := Build(s, []string{"hy4", "hy4", "bad id", "-flag"})
	if len(a) != 1 || a[0].Context != 1024000 {
		t.Fatal(a)
	}
	s.Label = "rename"
	if Build(s, []string{"hy4"})[0].ID != a[0].ID {
		t.Fatal("unstable")
	}
	s.Key++
	b := Build(s, []string{"hy4"})[0]
	p := Build(Source{Plan: "abc"}, []string{"hy4"})[0]
	if a[0].ID == b.ID || p.ID == b.ID || p.Messages {
		t.Fatal(b, p)
	}
}

func TestCategory(t *testing.T) {
	ms := Build(Source{Provider: 1, Key: 1}, []string{"text-embedding-3", "sora", "whisper-1", "codex-mini", "hy4"})
	for i, m := range ms {
		if m.Chat != (i >= 3) || m.Kind == "" {
			t.Fatal(m)
		}
	}
}
