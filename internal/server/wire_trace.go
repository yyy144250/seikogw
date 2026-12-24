package server

import (
	"io"
	"net/http"

	"github.com/yyy144250/seikogw/internal/trace"
)

// A driver may rewrite the adapter's payload. Never consume the live body
// or infer the driver's final fields from the pre-driver plan.
func driverEffort(path string, req *http.Request) string {
	if req.GetBody == nil || req.ContentLength > trace.MaxBytes {
		return "unknown"
	}
	copyBody, err := req.GetBody()
	if err != nil {
		return "unknown"
	}
	defer copyBody.Close()
	body, err := io.ReadAll(io.LimitReader(copyBody, trace.MaxBytes+1))
	if err != nil {
		return "unknown"
	}
	return trace.Effort(path, body)
}

func (g *gateway) sendAttempt(t *target, p plan, req *http.Request, record *trace.Trace, fallback bool) (*http.Response, error) {
	if record == nil {
		return g.client.Do(req)
	}
	a := trace.Attempt{Protocol: p.path, Fallback: fallback}
	if t.Driver == nil {
		a.Effort = trace.Effort(p.path, p.body)
	} else {
		a.Effort = driverEffort(p.path, req)
	}
	res, err := g.client.Do(req)
	if res != nil {
		a.Status = res.StatusCode
	}
	record.Add(a)
	return res, err
}
