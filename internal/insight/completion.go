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
