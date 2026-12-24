package trace

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strconv"
)

type Report struct {
	Trace
	FirstChange int `json:",omitempty"`
	Incomplete  bool
}

func recognized(s string) bool { return s == "unset" || knownEffort(s) }
func valid(s string) bool      { return recognized(s) || s == "unknown" || s == "other" }

// Inspect accepts a single, bounded gateway trace, never a raw call or log.
// Even an imported file can only contribute protocol paths and known enums.
func Inspect(r io.Reader) (Report, error) {
	const limit = 16 << 10
	var in struct {
		Version int
		Trace
	}
	invalid := errors.New("需要版本 1 的请求路径摘要（最多 16 KiB、32 次尝试）")
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil || len(data) > limit || !json.Valid(data) {
		return Report{}, invalid
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if d.Decode(&in) != nil || in.Version != 1 || !valid(in.Inbound) || len(in.Attempts) == 0 || len(in.Attempts) > maxAttempts {
		return Report{}, invalid
	}
	if v := in.OutputLimit; v != "" && v != "unknown" && v != "unset" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n <= 0 || strconv.FormatInt(n, 10) != v {
			return Report{}, invalid
		}
	}
	for _, a := range in.Attempts {
		switch a.Protocol {
		case "/v1/responses", "/v1/chat/completions", "/v1/messages":
		default:
			return Report{}, invalid
		}
		if !valid(a.Effort) || (a.Status != 0 && (a.Status < 100 || a.Status > 599)) {
			return Report{}, invalid
		}
	}
	return in.Trace.EffortReport(), nil
}

// EffortReport compares observed outbound parameters to the gateway input.
// An incomplete path cannot establish that every attempt matched.
func (t Trace) EffortReport() Report {
	report := Report{Trace: t, Incomplete: t.Truncated || len(t.Attempts) == 0}
	for i, a := range t.Attempts {
		if !recognized(a.Effort) || !recognized(t.Inbound) {
			report.Incomplete = true
		} else if report.FirstChange == 0 && a.Effort != t.Inbound {
			report.FirstChange = i + 1
		}
		if a.Relay || a.Status == 0 {
			report.Incomplete = true
		}
	}
	return report
}
