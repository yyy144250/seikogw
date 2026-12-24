package local

import (
	"encoding/json"
	"testing"
)

func TestComparison(t *testing.T) {
	s := fixture(t, "stream-format")
	c, _ := s.Candidate("partial")
	a := s.Record(t.Context(), c)
	data, _ := json.Marshal(a)
	var b Run
	if json.Unmarshal(data, &b) != nil || a.Status != Failed || a.ElapsedNS <= 0 || CompareRuns(a, b).Confidence != Comparable {
		t.Fatal(a)
	}
	b.Conditions.Toolchain = "another"
	if got := CompareRuns(a, b); got.Confidence != Different || got.Diff != nil {
		t.Fatal(got)
	}
	b.Conditions.Toolchain = ""
	if got := CompareRuns(a, b); got.Confidence != Unknown || got.Diff != nil {
		t.Fatal(got)
	}
	b.Conditions = a.Conditions
	delete(b.Checks, b.Assertions[0])
	if CompareRuns(a, b).Confidence != Unknown || CompareRuns(Run{}, Run{}).Confidence != Unknown {
		t.Fatal("missing evidence")
	}
}
