package workbuddy

import (
	"github.com/yyy144250/seikogw/internal/agent"
	"github.com/yyy144250/seikogw/internal/catalog"
	"strings"
	"testing"
)

func TestMerge(t *testing.T) {
	a := Adapter{}
	z := agent.Binding{}
	b := agent.Binding{Models: catalog.Build(catalog.Source{Provider: 1, Key: 2}, []string{"hy4"}), Token: "gateway", URL: "localhost"}
	for _, original := range []string{`[{"id":"other","local":true}]`, `{"models":[{"id":"other"}],"availableModels":["other"],"exact":9999999999999999999}`} {
		changed, e := a.Render([]byte(original), z, b)
		if e != nil || !strings.Contains(string(changed), "gateway") {
			t.Fatal(e)
		}
		if _, e = a.Render(changed, z, b); e == nil {
			t.Fatal("collision")
		}
		restored, e := a.Render(changed, b, z)
		if e != nil || !strings.Contains(string(restored), "other") || strings.Contains(string(restored), "gateway") || original[0] == '{' && !strings.Contains(string(restored), "9999999999999999999") {
			t.Fatal(e)
		}
	}
	if _, e := a.Render([]byte("oops"), z, b); e == nil {
		t.Fatal("invalid")
	}
}
