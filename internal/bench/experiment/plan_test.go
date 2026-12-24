package experiment

import (
	"os"
	"slices"
	"testing"
)

func example(t *testing.T) Plan {
	t.Helper()
	f, err := os.Open("../../../benchmarks/experiments/effort.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	p, err := Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	return p
}
func TestPlan(t *testing.T) {
	p := example(t)
	if len(p.Trials) != 12 || p.RequestBudget != 36 || p.Validate() != nil || p.Trials[2].Effort != "high" || p.ID == example(t).ID {
		t.Fatal(p)
	}
	b, err := Build(p.Config, p.ID)
	if err != nil || !slices.Equal(p.Trials, b.Trials) {
		t.Fatal("nonrepeatable")
	}
	p.Trials[0].Base = "HEAD"
	if p.Validate() == nil {
		t.Fatal("mutated plan")
	}
	for _, bad := range []func(*Config){
		func(c *Config) { c.Parallel = 0 }, func(c *Config) { c.Route = "outside" }, func(c *Config) { c.Mode = "live" }, func(c *Config) { c.Tasks = []string{"bad"} }, func(c *Config) { c.Repeats = 999 }, func(c *Config) { c.RequestLimit = 0 }, func(c *Config) { c.Efforts = []string{"high", "high"} },
	} {
		c := p.Config
		bad(&c)
		if _, err := Build(c, p.ID); err == nil {
			t.Fatal(c)
		}
	}
}
