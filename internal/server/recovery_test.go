package server

import (
	"github.com/yyy144250/seikogw/internal/config"
	"testing"
	"time"
)

func TestGroupRecovery(t *testing.T) {
	v := config.Target{Model: "group/a"}
	p := newPool(config.Config{Policy: config.Policy{Targets: []config.Target{v, v, {Model: "other"}}}})
	a, b := p.targets[0], p.targets[1]
	p.finish(a, 429, "60")
	p.finish(b, 429, "12")
	if n, _ := p.pause(v.Model, ""); n != 12 {
		t.Fatal(n)
	}
	b.until = time.Now().Add(-time.Second)
	if p.pick(v.Model, "", nil) != b || p.pick(v.Model, "", nil) != nil {
		t.Fatal("concurrent probes")
	}
	p.finish(b, 200, "")
	if p.pick(v.Model, "", nil) != b {
		t.Fatal("not restored")
	}
}
