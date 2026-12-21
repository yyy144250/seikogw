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
