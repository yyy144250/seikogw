package insight

import "testing"

func TestAttribution(t *testing.T) {
	var v Tracker
	var a, b Event
	v.Set("one")
	v.Begin(&a)
	v.Set("")
	v.Set("one")
	v.Begin(&b)
	if a.Task.ID == "" || a.Task.ID == b.Task.ID {
		t.Fatal(a, b)
	}
}

type discard struct{}

func (discard) Record(Event) {}
func TestTaskBudget(t *testing.T) {
	tr := Tracker{Sink: discard{}}
	tr.Budget("demo", 5, 1)
	a, b := Event{ID: "a"}, Event{ID: "b"}
	if tr.Begin(&a) != nil || tr.Begin(&b) == nil {
		t.Fatal("parallel accepted")
	}
	tr.Record(b)
	if tr.Begin(&b) == nil {
		t.Fatal("released reservation")
	}
	a.Priced = true
	a.Cost = 1
	tr.Record(a)
	if tr.Begin(&b) == nil {
		t.Fatal("overspend")
	}
	tr.Set("")
	tr.Budget("unknown", 0, 2)
	tr.Begin(&b)
	tr.Record(b)
	if !tr.Current().Uncertain || tr.Begin(&a) == nil {
		t.Fatal("unknown")
	}
	tr.Set("")
	tr.Budget("cap", 1, 0)
	if tr.Begin(&a) != nil || tr.Begin(&b) == nil {
		t.Fatal("request cap")
	}
}

func TestIndependentRuns(t *testing.T) {
	a, err := NewRun(discard{}, "same", 1, 5)
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewRun(discard{}, "same", 1, 5)
	if err != nil {
		t.Fatal(err)
	}
	x, y := Event{ID: "a", Priced: true, Cost: 1}, Event{ID: "b", Priced: true, Cost: 2}
	if a.Begin(&x) != nil || b.Begin(&y) != nil || x.Task.ID == y.Task.ID {
		t.Fatal("independent reservations")
	}
	b.Record(y)
	a.Record(x)
	if a.Current().Spent != 1 || b.Current().Spent != 2 || a.Begin(&Event{}) == nil {
		t.Fatal("settlement")
	}
	if a.Extend(y.Task.ID, 1, 5) == nil || a.Extend(x.Task.ID, 1, -1) == nil {
		t.Fatal("invalid change")
	}
	done := make(chan error, 2)
	for range 2 {
		go func() { done <- a.Extend(x.Task.ID, 1, 5) }()
	}
	if (<-done == nil) == (<-done == nil) || a.Current().Limit != 6 || b.Current().Limit != 1 {
		t.Fatal("duplicate extension")
	}
	if a.Begin(&Event{ID: "c"}) != nil || b.Begin(&Event{ID: "d"}) == nil {
		t.Fatal("wrong cap")
	}
}
