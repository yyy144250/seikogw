package requestshape

import "testing"

func TestGrowthDirection(t *testing.T) {
	a := Reading{Index: 1, Shape: &Shape{Version: Version, Total: 100, Messages: 88, Results: 10, Other: 2}}
	b := Reading{Index: 2, Shape: &Shape{Version: Version, Total: 120, Messages: 48, Results: 70, Other: 2}}
	c, why := Difference(a, b)
	if c == nil || why != "" || c.Part != "results" || c.Delta != 20 || c.PartDelta != 60 {
		t.Fatal(c, why)
	}
	d := Reading{Index: 3, Shape: a.Shape}
	c, _ = Difference(b, d)
	if c == nil || c.Part != "results" || c.Delta != -20 || c.PartDelta != -60 {
		t.Fatal(c)
	}
	b.Shape = &Shape{Version: Version, Total: 120, Messages: 98, Results: 20, Other: 2}
	c, _ = Difference(a, b)
	if c == nil || c.Part != "" || c.PartDelta != 0 || c.Delta != 20 {
		t.Fatal(c)
	}
	b.Shape.Total = 100
	b.Shape.Messages = 78
	if c, _ = Difference(a, b); c == nil || c.Delta != 0 || c.Part != "" {
		t.Fatal(c)
	}
}
func TestGrowthSequence(t *testing.T) {
	var q Sequence
	s := Shape{Version: Version, Other: 2}
	for i, n := range []int{1, 8, 3, 10, 10, 2} {
		s.Total, s.Tools = n+2, n
		q.Observe(100+int64(i)*10, 1, &s)
	}
	for range 2 {
		g := q.Report()
		if g.Requests != 6 || g.Compared != 5 || g.Increases != 2 || g.Decreases != 2 || g.Rise.Index != 2 || g.Rise.Part != "tools" || g.Fall.Index != 6 || g.Fall.Delta != -8 {
			t.Fatal(g)
		}
	}
}
func TestGrowthGaps(t *testing.T) {
	var q Sequence
	s := Measure([]byte("{}"))
	q.Observe(1, 2, s)
	q.Observe(10, 40, s)
	if q.Report().Compared != 1 {
		t.Fatal(q.Report())
	}
	q.Observe(20, 1, s)
	q.Observe(30, 1, s)
	q.Observe(50, 1, s)
	q.Observe(60, 1, s)
	q.Observe(70, 1, nil)
	q.Observe(80, 1, s)
	q.Observe(90, 1, &Shape{Total: 4, Other: 5})
	q.Observe(100, 1, s)
	q.Observe(110, 1, &Shape{Total: 200, Tools: 198, Other: 2})
	q.Observe(120, 0, s)
	q.Observe(130, 1, s)
	q.Observe(140, 1, Measure([]byte(`{"input":1}`)))
	if g := q.Report(); g.Compared != 1 || g.Rise == nil || g.Rise.Index != 14 || g.Fall != nil {
		t.Fatal(g)
	}
}
