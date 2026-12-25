package insight

// RequestContext is local only. The brief projects counts, comparison states
// and relative observations, never identifiers or arbitrary diagnostics.
type RequestContext struct {
	Calls, Completed, Failures, SameFailure, Canceled, Unconfirmed int
	VerifiedAccount                                                bool
	PreviousVersionKnown, VersionChanged                           bool
	HasSession                                                     bool
	Before, After                                                  *Event
	FollowState                                                    string
	Later                                                          *Event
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
	c.Calls++
	switch item.Result() {
	case "success":
		c.Completed++
	case "failure":
		c.Failures++
		if p := item.Explain(); p != nil && p.Code != "unknown_502" && base.Status == item.Status {
			if b := base.Explain(); b != nil && b.Code == p.Code && b.UpstreamStatus == p.UpstreamStatus {
				c.SameFailure++
			}
		}
	case "canceled":
		c.Canceled++
	default:
		c.Unconfirmed++
	}
}
