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
