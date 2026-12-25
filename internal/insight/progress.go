package insight

import "slices"

// PurposeKind is the shared allowlist for local accounting and progress.
func (e *Event) PurposeKind() string {
	switch e.Purpose {
	case "ordinary", "title", "description", "suggestion", "safety", "approval", "review", "compact", "memory", "subagent":
		return e.Purpose
	}
	return "unknown"
}

type ProgressStep struct {
	ID, Purpose, State string
	At                 int64
	Status             int
}

type Progress struct {
	UnknownReplies, UnknownTools                    int
	Ordinary, Auxiliary, Unknown, Overlapping       int
	Replies, Tools, Failures, Canceled, Unconfirmed int // ordinary calls only
	Steps                                           []ProgressStep
}

func progressState(e *Event) string {
	switch e.Result() {
	case "failure":
		return "failure"
	case "canceled":
		return "canceled"
	case "success":
		if e.StreamEnd != "" {
			switch e.Generation {
			case GenStop:
				if len(e.Requested) == 0 {
					return "reply"
				}
			case GenTools:
				return "tools"
			}
		}
	}
	return "unconfirmed"
}

// Observe consumes a single resolved session in ascending start order.
// Calls overlapping the anchor cannot establish activity after it ended.
// Keep the first three, latest and last example of each ordinary outcome.
func (p *Progress) Observe(base, e *Event) {
	if e.ID == base.ID || e.At < base.At {
		return
	}
	if base.DurationMS < 0 || float64(e.At-base.At) <= base.DurationMS {
		p.Overlapping++
		return
	}
	step := ProgressStep{e.ID, e.PurposeKind(), progressState(e), e.At, e.Status}
	switch step.Purpose {
	case "ordinary":
		p.Ordinary++
		switch step.State {
		case "reply":
			p.Replies++
		case "tools":
			p.Tools++
		case "failure":
			p.Failures++
		case "canceled":
			p.Canceled++
		default:
			p.Unconfirmed++
		}
	case "unknown":
		p.Unknown++
		if step.State == "reply" {
			p.UnknownReplies++
		} else if step.State == "tools" {
			p.UnknownTools++
		}
	default:
		p.Auxiliary++
	}
	// Remove superseded examples without changing the chronological order.
	if len(p.Steps) > 3 {
		p.Steps = append(p.Steps[:3], slices.DeleteFunc(p.Steps[3:], func(s ProgressStep) bool {
			keep := s.Purpose == "ordinary" || s.Purpose == "unknown" && (s.State == "tools" || s.State == "reply")
			return !keep || step.Purpose == s.Purpose && step.State == s.State
		})...)
	}
	p.Steps = append(p.Steps, step)
}
