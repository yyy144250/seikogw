package cost

import (
	"io"
	"math"
	"strings"
	"testing"
)

const a = `{"Version":1,"Day":"2026-12-23","Revision":1,"Exit":"00000000-0000-4000-8000-000000000001","Buckets":[{"Origin":"00000000-0000-4000-8000-000000000001","Hour":1,"Requests":1,"Known":1,"Tokens":21,"Priced":1,"Cost":0.25}]}`

func read(s ...string) []io.Reader {
	var inputs []io.Reader
	for _, v := range s {
		inputs = append(inputs, strings.NewReader(v))
	}
	return inputs
}
func TestLatestPerExit(t *testing.T) {
	newer := strings.Replace(strings.Replace(a, `"Revision":1`, `"Revision":2`, 1), "0.25", "0.5", 1)
	b := strings.Replace(a, "000000000001", "000000000002", 1)
	zero := 0.
	r, err := Reconcile(read(newer, a, b, newer), &zero)
	if err != nil || r.Exits != 2 || r.Requests != 2 || r.Tokens != 42 || *r.Estimated != 0.75 || *r.Gap != -.75 {
		t.Fatal(r, err)
	}
}
func TestUnknown(t *testing.T) {
	unknown := strings.Replace(a, `"Priced":1,"Cost":0.25`, `"Priced":0`, 1)
	bill := 1.
	r, err := Reconcile(read(unknown), &bill)
	if err != nil || r.Estimated != nil || r.Gap != nil {
		t.Fatal(r, err)
	}
}
func TestRejectConflict(t *testing.T) {
	for _, s := range []string{strings.Replace(a, "0.25", "0.5", 1), strings.Replace(a, "23", "24", 1), a + a, `{"extra":true}`, "null"} {
		if _, err := Reconcile(read(a, s), nil); err == nil {
			t.Fatal("bad input accepted")
		}
	}
	nan := math.NaN()
	if _, err := Reconcile(read(a), &nan); err == nil {
		t.Fatal("accepted nan")
	}
}
