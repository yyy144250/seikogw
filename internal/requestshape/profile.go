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
	prominent                           [4]int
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
	} else {
		for i, size := range [...]int{s.Instructions, s.Tools, s.Messages, s.Results} {
			if size >= 8<<10 && size*2 > s.Total {
				p.prominent[i]++
			}
		}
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

// Pattern identifies a recurring large part, not identical content or a
// saving. Missing, invalid and legacy samples count only in the denominator.
type Pattern struct {
	Part string
	Hits int
}

func (p *Profile) Recurring() *Pattern {
	for i, hits := range p.prominent {
		if hits >= 3 && hits*3 >= p.Requests*2 {
			names := [...]string{"instructions", "tools", "messages", "results"}
			return &Pattern{Part: names[i], Hits: hits}
		}
	}
	return nil
}
