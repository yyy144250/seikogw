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

// Result preserves historical transport counts when stream mode wasn't recorded.
// Calls known to request a stream need positive terminal evidence.
func (e *Event) Result() string {
	switch {
	case e.Status == 499 || e.StreamEnd == Canceled:
		return "canceled"
	case e.Status >= 400 || e.Failure != "" || e.StreamEnd == StreamFailed || e.StreamEnd == Incomplete:
		return "failure"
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
