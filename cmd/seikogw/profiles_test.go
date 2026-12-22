package main

import (
	"github.com/yyy144250/seikogw/internal/config"
	"github.com/yyy144250/seikogw/internal/localfile"
	"testing"
)

func TestClientGrant(t *testing.T) {
	tempDB(t)
	p, path, _ := loadService()
	a := p.grant("a", []string{"one"})
	b := p.grant("b", nil)
	if e := localfile.Write(path, p); e != nil {
		t.Fatal(e)
	}
	q, _, e := loadService()
	if e != nil || q.grant("a", nil).Token != a.Token || a.Token == b.Token {
		t.Fatal("identity")
	}
	c := config.Config{Policy: config.Policy{Targets: []config.Target{{Model: "one"}, {Model: "other"}, {}}}}
	if len(a.scoped(c).Policy.Targets) != 1 || len(b.scoped(c).Policy.Targets) != 0 {
		t.Fatal("model leak")
	}
}
