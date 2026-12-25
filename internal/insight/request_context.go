package insight

// RequestContext is local only. The brief projects counts, comparison states
// and relative observations, never identifiers or arbitrary diagnostics.
type RequestContext struct {
	Progress                                                       Progress
	Calls, Completed, Failures, SameFailure, Canceled, Unconfirmed int
	Earlier, LaterWindow                                           WindowResults
	VerifiedAccount                                                bool
	PreviousVersionKnown, VersionChanged                           bool
	HasSession                                                     bool
	Before, After                                                  *Event
	FollowState                                                    string
	Later                                                          *Event
}

// WindowResults distinguishes observed replies from a request to run a tool.
// It does not establish task delivery or the identity of a retry.
type WindowResults struct {
	Calls, Replies, Tools, Failures, SameFailure int
}

func (e *Event) SameEntry(other *Event) bool {
	return e.Client != "" && e.Model != "" && e.Client == other.Client && e.Model == other.Model &&
		e.OriginDevice == other.OriginDevice && e.CodexBuiltin == other.CodexBuiltin &&
		e.Task.ID == other.Task.ID && e.Path == other.Path && e.Purpose == other.Purpose
}

// Observe in newest-first order. These counts describe traffic around a
// symptom. They must not be used to infer recovery, retries or causation.
func (c *RequestContext) Observe(base, item *Event) {
	if base.ID != item.ID && !base.SameEntry(item) {
		return
	}
	if item.At < base.At && !c.PreviousVersionKnown && base.LauncherRevision != "" && item.LauncherRevision != "" {
		c.PreviousVersionKnown = true
		c.VersionChanged = item.LauncherRevision != base.LauncherRevision
	}
	if item.Provider != base.Provider || item.SourceKind != base.SourceKind || item.AccountRef != base.AccountRef || item.Upstream != base.Upstream {
		return
	}
	c.VerifiedAccount = base.AccountRef != "" && base.Provider != 0
	// Overlapping calls still count towards the window total but cannot
	// show what happened before or after the selected call.
	var side *WindowResults
	if item.ID != base.ID && base.DurationMS >= 0 && item.DurationMS >= 0 {
		switch {
		case float64(item.At-base.At) > base.DurationMS:
			side = &c.LaterWindow
		case float64(base.At-item.At) > item.DurationMS:
			side = &c.Earlier
		}
	}
	if side != nil {
		side.Calls++
	}
	c.Calls++
	switch item.Result() {
	case "success":
		c.Completed++
		if side != nil && item.StreamEnd != "" {
			switch item.Generation {
			case GenStop:
				side.Replies++
			case GenTools:
				side.Tools++
			}
		}
	case "failure":
		c.Failures++
		if side != nil {
			side.Failures++
		}
		if p := item.Explain(); p != nil && p.Code != "unknown_502" && base.Status == item.Status {
			if b := base.Explain(); b != nil && b.Code == p.Code && b.UpstreamStatus == p.UpstreamStatus {
				c.SameFailure++
				if side != nil {
					side.SameFailure++
				}
			}
		}
	case "canceled":
		c.Canceled++
	default:
		c.Unconfirmed++
	}
}
