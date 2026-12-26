package store

import (
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/requestshape"
)

// ContextReport keeps payload structure separate from repeated output
// values. The latter are measured independently and must not be added to
// the five buckets. Samples and tool names are local to the desktop.
type ContextReport struct {
	requestshape.Profile
	Growth                      requestshape.Growth
	Pattern                     *requestshape.Pattern
	RepeatCount, UnknownRepeats int
	RepeatBytes                 int64
	Partial                     bool
	Repeated                    []ToolCarrier
	Coach                       []ContextAdvice
}

type sessionEvidence struct {
	observations sessionObservations
	carriage     carriageIndex
	profile      requestshape.Profile
	sequence     requestshape.Sequence
}

func (g *sessionEvidence) add(e *insight.Event) {
	g.observations.add(e)
	g.carriage.add(e)
	g.profile.Observe(e.ID, e.Inbound)
	g.sequence.Observe(e.At, e.DurationMS, e.Inbound)
}

func (g *sessionEvidence) context(c Carriage) ContextReport {
	r := ContextReport{
		Profile: g.profile, Growth: g.sequence.Report(), Pattern: g.profile.Recurring(),
		RepeatCount: c.Count, UnknownRepeats: c.Unknown, RepeatBytes: c.Bytes,
		Partial: c.Partial, Repeated: g.carriage.leaders(),
	}
	r.Coach = contextAdvice(r)
	return r
}
