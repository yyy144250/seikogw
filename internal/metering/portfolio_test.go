package metering

import (
	"github.com/yyy144250/seikogw/internal/insight"
	"testing"
)

func TestPortfolio(t *testing.T) {
	for _, sel := range []string{"", "a", "-"} {
		b := NewPortfolio(0, 86400000, sel)
		for i := range 1201 {
			e := insight.Event{ID: "demo", Project: "same", ProjectID: "b", Status: 200, Known: true, Input: 10, At: 3600000, Reasoning: 1, Output: 1, Session: "s"}
			if i == 0 {
				e.ProjectID = "a"
				e.Generation = "truncated"
				e.Provider = -2
				e.Priced = true
				e.Cost = 1
			}
			if i == 1 {
				e.ProjectID = ""
				e.Known = false
			}
			b.Add(&e)
			e.RelayOnly = true
			b.Add(&e)
		}
		r := b.Report()
		if len(r.Projects) != 3 || r.Summary.Cost != 0 || r.Series[1].Requests != r.Summary.Requests || r.Sessions != 1 {
			t.Fatal(r.Summary)
		}
		if sel == "a" && (r.Summary.Issues != 1 || r.Summary.Subscription != 1 || r.Summary.Requests != 1) {
			t.Fatal(r.Summary)
		}
		if sel == "-" && r.Summary.Known != 0 {
			t.Fatal(r.Summary)
		}
		if sel == "" && r.Summary.Requests != 1201 {
			t.Fatal(r.Summary)
		}
	}
}
