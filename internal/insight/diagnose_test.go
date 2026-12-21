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
