package agentdata

import "github.com/yyy144250/seikogw/internal/requestshape"

// Context exposes only counts. Tool names, sample links and repeated
// result details stay out of this projection even when amounts are enabled.
type Context struct {
	Requests int           `json:"requests"`
	Measured int           `json:"measured"`
	Invalid  int           `json:"invalid"`
	Legacy   int           `json:"legacy"`
	Total    int64         `json:"total_json_bytes,omitempty"`
	Parts    *ContextParts `json:"parts_json_bytes,omitempty"`
	Peak     int           `json:"peak_request_json_bytes,omitempty"`
	Latest   int           `json:"latest_measured_request_json_bytes,omitempty"`
}

type ContextParts struct {
	Instructions int64 `json:"instructions"`
	Tools        int64 `json:"tools"`
	Messages     int64 `json:"messages"`
	Results      int64 `json:"results"`
	Other        int64 `json:"other"`
}

func contextSummary(p requestshape.Profile) *Context {
	if p.Requests == 0 {
		return nil
	}
	c := &Context{Requests: p.Requests, Measured: p.Measured, Invalid: p.Invalid, Legacy: p.Legacy}
	if p.Measured == 0 {
		return c
	}
	// Valid JSON objects take at least two bytes. Individual buckets can
	// legitimately measure zero and must still appear together.
	t := p.Total
	c.Total = t.Total
	c.Parts = &ContextParts{Instructions: t.Instructions, Tools: t.Tools, Messages: t.Messages, Results: t.Results, Other: t.Other}
	if p.Peak != nil {
		c.Peak = p.Peak.Shape.Total
	}
	if p.Latest != nil {
		c.Latest = p.Latest.Shape.Total
	}
	return c
}
