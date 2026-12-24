package insight

// StreamEnd describes observed protocol evidence, independent of HTTP and usage.
// Empty means no instrumentation (legacy). It does not imply completion.
type StreamEnd string

const (
	NonStream    StreamEnd = "none"
	Completed    StreamEnd = "complete"
	StreamFailed StreamEnd = "failed"
	Incomplete   StreamEnd = "incomplete"
	MissingEnd   StreamEnd = "missing"
	Canceled     StreamEnd = "canceled"
	Uncertain    StreamEnd = "unknown"
)

// Generation is a closed set of labels, never a provider's raw reason or refusal.
// An empty value records no usable reason, including historical events.
const (
	GenContextLimit = "context_limit"
	GenConflict     = "conflict"
	GenTruncated    = "truncated"
	GenFiltered     = "filtered"
	GenRefused      = "refused"
	GenFailed       = "failed"
	GenIncomplete   = "incomplete"
	GenStop         = "stop"
	GenTools        = "tools"
	GenUnknown      = "unknown"
)

// GenerationLimited groups requests stopped by a known constraint or policy.
// These outcomes do not establish an outage of the provider.
func (e *Event) GenerationLimited() bool {
	switch e.Generation {
	case GenTruncated, GenContextLimit, GenFiltered, GenRefused, GenIncomplete:
		return true
	}
	return false
}

// Result preserves historical transport counts when stream mode wasn't recorded.
// Calls known to request a stream need positive terminal evidence.
func (e *Event) Result() string {
	switch {
	case e.Status == 499 || e.StreamEnd == Canceled:
		return "canceled"
	case e.Status >= 400 || e.Failure != "" || e.StreamEnd == StreamFailed || e.StreamEnd == Incomplete:
		return "failure"
	case e.GenerationLimited() || e.Generation == GenFailed:
		return "failure"
	case e.Generation != "" && e.Generation != GenStop && e.Generation != GenTools:
		return "unknown"
	case e.Status < 200 || e.Status >= 300:
		return "unknown"
	case e.StreamEnd == Completed:
		return "success"
	case e.StreamEnd != "" && e.StreamEnd != NonStream || e.StreamRequested != nil && *e.StreamRequested:
		return "unknown"
	default:
		return "success"
	}
}
