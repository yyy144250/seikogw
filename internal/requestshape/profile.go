package requestshape

// Totals counts inbound JSON bytes across measured requests. It is separate
// from Shape because a session can exceed the single-request limit.
type Totals struct {
	Total, Instructions, Tools, Messages, Results, Other int64
}

// Sample is a local link. Shape is copied so callers can reuse their buffers.
type Sample struct {
	ID    string
	Shape Shape
}

type Profile struct {
	Requests, Measured, Invalid, Legacy int
	Total                               Totals
	Peak, Latest                        *Sample
}

// Observe visits requests in start time and journal order, retaining only
// two samples. The first largest request wins ties. "Latest" is always the
// latest measured request, even if another unmeasured request follows.
func (p *Profile) Observe(id string, s *Shape) {
	p.Requests++
	if s == nil {
		return
	}
	if !s.Valid() {
		p.Invalid++
		return
	}
	p.Measured++
	if s.Version == 0 {
		p.Legacy++
	}
	t := &p.Total
	t.Total += int64(s.Total)
	t.Instructions += int64(s.Instructions)
	t.Tools += int64(s.Tools)
	t.Messages += int64(s.Messages)
	t.Results += int64(s.Results)
	t.Other += int64(s.Other)
	if p.Latest == nil {
		p.Latest = &Sample{}
	}
	*p.Latest = Sample{id, *s}
	if p.Peak == nil || s.Total > p.Peak.Shape.Total {
		if p.Peak == nil {
			p.Peak = &Sample{}
		}
		*p.Peak = *p.Latest
	}
}
