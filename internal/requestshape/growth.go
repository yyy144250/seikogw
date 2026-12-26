package requestshape

// Reading represents one request, including gaps. Index starts at one in
// start-time order. Overlap includes calls that started before this request.
type Reading struct {
	Index           int
	Shape           *Shape
	NoTime, Overlap bool
}

// Change compares two complete, adjacent partitions. A positive component
// can exceed the net growth when another component shrinks at the same time.
type Change struct {
	Index, Delta int
	Part         string
	PartDelta    int
}

// Difference describes observed bytes, without attributing the change to a
// tool, a user action or a price. Gaps must never be bridged.
func Difference(a, b Reading) (*Change, string) {
	switch {
	case !b.Shape.Valid():
		return nil, "missing"
	case b.Index == 1:
		return nil, "first"
	case a.Index != b.Index-1 || !a.Shape.Valid():
		return nil, "previous_missing"
	case a.Shape.Version != b.Shape.Version:
		return nil, "version"
	case a.NoTime || b.NoTime:
		return nil, "timing"
	case a.Overlap || b.Overlap:
		return nil, "overlap"
	}
	x, y := a.Shape, b.Shape
	c := &Change{Index: b.Index, Delta: y.Total - x.Total}
	if c.Delta == 0 {
		return c, ""
	}
	largest := 0
	for _, d := range []struct {
		part string
		size int
	}{
		{"instructions", y.Instructions - x.Instructions},
		{"tools", y.Tools - x.Tools},
		{"messages", y.Messages - x.Messages},
		{"results", y.Results - x.Results},
		{"other", y.Other - x.Other},
	} {
		n := d.size
		if c.Delta < 0 {
			n = -n
		}
		if n > largest {
			largest, c.Part, c.PartDelta = n, d.part, d.size
		} else if n == largest {
			c.Part, c.PartDelta = "", 0
		}
	}
	return c, ""
}

type Growth struct {
	Requests, Compared, Increases, Decreases int
	Rise, Fall                               *Change
	Spikes                                   int
	Spike                                    *Spike
}

// Sequence looks one request ahead. A later start can still disqualify a
// pending step. Keep only two shapes and a running end time even for long sessions.
type Sequence struct {
	g                 Growth
	previous, pending Reading
	until             int64
	spikes            [2]Spike
}

func (q *Sequence) Observe(at int64, durationMS float64, s *Shape) {
	busy := at <= q.until
	if busy && q.pending.Index > 0 {
		// A nested request already overlaps the longer one. Otherwise
		// until is the end of the pending request itself.
		q.pending.Overlap = true
	}
	q.advance()
	q.g.Requests++
	q.pending = Reading{Index: q.g.Requests, NoTime: at <= 0 || durationMS <= 0, Overlap: busy}
	if s.Valid() {
		v := *s
		q.pending.Shape = &v
	}
	q.until = max(q.until, at+int64(max(durationMS, 0)))
}

func (q *Sequence) advance() {
	if q.pending.Index == 0 {
		return
	}
	c, _ := Difference(q.previous, q.pending)
	q.trackSpikes(c)
	q.previous = q.pending
	if c == nil {
		return
	}
	g := &q.g
	g.Compared++
	if c.Delta > 0 {
		g.Increases++
		if g.Rise == nil || c.Delta > g.Rise.Delta {
			g.Rise = c
		}
	}
	if c.Delta < 0 {
		g.Decreases++
		if g.Fall == nil || c.Delta < g.Fall.Delta {
			g.Fall = c
		}
	}
}

// Report flushes a copy so repeated reads cannot count the last step twice.
func (q Sequence) Report() Growth {
	q.advance()
	q.finishSpikes()
	return q.g
}

// IncludePriorEnd excludes overlaps at a time-window boundary without counting
// the earlier request's bytes or using it as a comparison baseline.
func (q *Sequence) IncludePriorEnd(end int64) {
	q.until = max(q.until, end)
}
