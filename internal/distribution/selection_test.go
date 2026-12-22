package distribution

import (
	"github.com/yyy144250/seikogw/internal/agent"
	"github.com/yyy144250/seikogw/internal/catalog"
	"testing"
)

func TestSelection(t *testing.T) {
	ms := catalog.Build(catalog.Source{Plan: "a"}, []string{"a", "b"})
	spec := agent.Spec{Protocol: "chat", Multiple: true}
	a, b := ms[0].ID, ms[1].ID
	for _, ids := range [][]string{nil, {a, a}, {"unknown"}} {
		if _, e := Select(spec, ms, ids); e == nil {
			t.Fatal(ids)
		}
	}
	if got, e := Select(spec, ms, []string{b, a}); e != nil || got[0].ID != b {
		t.Fatal(got, e)
	}
	spec.Multiple = false
	if _, e := Select(spec, ms, []string{b, a}); e == nil {
		t.Fatal("too many")
	}
	spec.Protocol = "messages"
	if _, e := Select(spec, ms, []string{a}); e == nil {
		t.Fatal("protocol")
	}
}
