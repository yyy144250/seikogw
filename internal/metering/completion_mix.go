package metering

// Symmetric decomposition on the common support. Each group receives the
// mean of its two within-period shares, so population size alone cannot
// give one period extra influence. The two terms add to the observed
// completion change on matched requests only.
func (r *QualityReview) decompose() {
	a, b := &r.Previous, &r.Current
	r.Verdict = "insufficient"
	if r.Common == 0 {
		if a.Unmatched > 0 && b.Unmatched > 0 && !r.Overflow {
			r.Verdict = "no_overlap"
		}
		return
	}
	sparse := r.Overflow || min(a.Matched, b.Matched) < 20 || a.Matched*5 < a.Requests*4 || b.Matched*5 < b.Requests*4
	// Groups have a stable order, including ties, before adding floats.
	for _, g := range r.Groups {
		x, y := g.Previous, g.Current
		if x.Requests == 0 || y.Requests == 0 {
			continue
		}
		if min(x.Requests, y.Requests) < 5 {
			sparse = true
		}
		left, right := float64(x.Requests)/float64(a.Matched), float64(y.Requests)/float64(b.Matched)
		before, after := float64(x.Success)/float64(x.Requests), float64(y.Success)/float64(y.Requests)
		g.Weight = (left + right) / 2
		a.Adjusted += g.Weight * before
		b.Adjusted += g.Weight * after
		r.MixChange += (right - left) * (before + after) / 2
	}
	r.RateChange = b.Adjusted - a.Adjusted
	if sparse {
		return
	}
	const drop = -.1 + 1e-12
	switch {
	case r.RateChange <= drop && r.MixChange <= drop:
		r.Verdict = "mixed"
	case r.RateChange <= drop:
		r.Verdict = "decline"
	case r.MixChange <= drop:
		r.Verdict = "mix"
	default:
		r.Verdict = "stable"
	}
}
