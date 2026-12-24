package metering

import (
	"github.com/yyy144250/seikogw/internal/insight"
	"testing"
)

func TestDrivers(t *testing.T) {
	var d Drivers
	e := insight.Event{Session: "s", ID: "later", Known: true, Priced: true, Input: 10000, Status: 200, Cost: 3, Inbound: &insight.Shape{Messages: 8192, Tools: 2048}}
	d.Add(&e, true)
	e.Input = 200
	e.ID = "early"
	d.Add(&e, true)
	e.Cost = 2
	d.Add(&e, false)
	e.SourceKind = "subscription"
	d.Add(&e, true)
	e.RelayOnly = true
	d.Add(&e, true)
	r := d.Report()
	if r.Model.Delta != 4 || r.Project.Volume != 2 || r.Model.Average != 2 || len(r.Hints) != 3 || r.Current.Priced != 2 || r.Current.Subscription != 1 {
		t.Fatal(r)
	}
}
