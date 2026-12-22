package insight

import "testing"

func TestRepeats(t *testing.T) {
	a := Tool{ID: "a", Action: "read", Result: "1", Bytes: 12}
	b := a
	b.ID = "b"
	r := []Event{{Session: "two", Tools: []Tool{b}}, {Session: "one", Tools: []Tool{a, b}}, {Session: "one", Tools: []Tool{a}}}
	Diagnose(r)
	if r[0].Repeats != 0 || r[1].Carried != 1 || r[1].RepeatedBytes != 12 || r[1].NewTools != 1 {
		t.Fatal(r)
	}
}
func TestGrowth(t *testing.T) {
	rows := []Event{{Session: "s", Known: true, Input: 125}, {Session: "s"}, {Session: "s", Known: true, Input: 25}}
	Diagnose(rows)
	if rows[0].Growth != 100 || rows[1].Growth != 0 {
		t.Fatal(rows)
	}
}
func TestLoops(t *testing.T) {
	var r []Event
	for i, id := range []string{"a", "b", "c", "d"} {
		r = append(r, Event{Session: "x", At: []int64{500000, 3000, 2000, 1000}[i], Tools: []Tool{{ID: id, Action: "same", Result: "same"}}})
	}
	Diagnose(r)
	if r[1].Alert == "" || r[0].Alert != "" || r[2].Alert != "" {
		t.Fatal(r)
	}
}
func TestNoCrossAccountAdvice(t *testing.T) {
	tool := Tool{ID: "x", Action: "same", Result: "same", Bytes: 100}
	r := []Event{{AccountRef: "a", Session: "s", Known: true, Input: 8000, Tools: []Tool{tool}}, {AccountRef: "b", Session: "s", Known: true, Input: 200, Tools: []Tool{tool}}}
	Diagnose(r)
	if r[0].Growth != 0 || r[0].Carried != 0 || r[0].Repeats != 0 {
		t.Fatal("cross-account attribution")
	}
}
func TestSeparateClients(t *testing.T) {
	rows := []Event{{Client: "a", Session: "one", Known: true, Input: 9000}, {Client: "b", Session: "one", Known: true, Input: 10}}
	Diagnose(rows)
	if rows[0].Growth != 0 {
		t.Fatal(rows)
	}
}
