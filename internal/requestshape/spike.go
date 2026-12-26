package requestshape

const (
	SpikeSustained = "sustained"
	SpikeReverted  = "reverted"
	SpikeUncertain = "uncertain"
)

// Spike describes a jump in total bytes. Last is the total at the last
// comparable follow-up (zero if none). Part only describes the initial jump.
type Spike struct {
	Change
	Before, After int
	State         string
	Followups     int
	Last          int
}

// Only two jumps can still be awaiting evidence, one per follow-up count.
// A gap closes both windows even when later requests have the same size.
func (q *Sequence) trackSpikes(c *Change) {
	if c == nil || q.pending.Shape.Version != Version {
		q.finishSpikes()
		return
	}
	total := q.pending.Shape.Total
	var next [2]Spike
	for _, s := range q.spikes {
		if s.Index == 0 {
			continue
		}
		s.Followups++
		s.Last = total
		// Both following requests must retain at least half the net increase.
		switch {
		case 2*(total-s.Before) < s.Delta:
			s.State = SpikeReverted
		case s.Followups == 2:
			s.State = SpikeSustained
		default:
			next[1] = s
			continue
		}
		q.g.considerSpike(s)
	}
	before := q.previous.Shape.Total
	if c.Delta >= 64<<10 || (c.Delta >= 16<<10 && 2*c.Delta >= before) {
		q.g.Spikes++
		next[0] = Spike{Change: *c, Before: before, After: total, State: SpikeUncertain}
	}
	q.spikes = next
}

func (q *Sequence) finishSpikes() {
	for _, s := range q.spikes {
		if s.Index != 0 {
			q.g.considerSpike(s)
		}
	}
	q.spikes = [2]Spike{}
}

// Candidates may finish out of order. Break ties by the earliest jump.
func (g *Growth) considerSpike(s Spike) {
	best := g.Spike
	var wins bool
	switch {
	case best == nil:
		wins = true
	case (s.State == SpikeSustained) != (best.State == SpikeSustained):
		wins = s.State == SpikeSustained
	case s.Delta != best.Delta:
		wins = s.Delta > best.Delta
	default:
		wins = s.Index < best.Index
	}
	if wins {
		g.Spike = &s
	}
}
