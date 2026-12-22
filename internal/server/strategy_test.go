package server

import (
	"github.com/yyy144250/seikogw/internal/config"
	"testing"
	"time"
)

func TestPeerStrategies(t *testing.T) {
	cfg := config.Config{Strategy: "cost", Policy: config.Policy{Targets: []config.Target{{InputPerMillion: 5, OutputPerMillion: 1}, {InputPerMillion: 1, OutputPerMillion: 2}, {}, {Priority: 1, InputPerMillion: .1, OutputPerMillion: .1}}}}
	p := newPool(cfg)
	if p.pick("", "", nil) != p.targets[1] {
		t.Fatal("pricing or priority")
	}
	p.strategy = "speed"
	for i, tgt := range p.targets {
		p.observeFirst(tgt, time.Duration(4-i)*time.Second)
	}
	if p.pick("", "", nil) != p.targets[2] {
		t.Fatal("speed")
	}
	p.finish(p.targets[2], 429, "30")
	if p.pick("", "", nil) != p.targets[1] {
		t.Fatal("cooldown")
	}
}
