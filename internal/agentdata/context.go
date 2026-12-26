package agentdata

import (
	"github.com/yyy144250/seikogw/internal/requestshape"
	"github.com/yyy144250/seikogw/internal/store"
)

// Context exposes counts and fixed suggestions. Tool names, sample links
// and result contents stay local even when amounts are enabled.
type Context struct {
	Requests int             `json:"requests"`
	Measured int             `json:"measured"`
	Invalid  int             `json:"invalid"`
	Legacy   int             `json:"legacy"`
	Total    int64           `json:"total_json_bytes,omitempty"`
	Parts    *ContextParts   `json:"parts_json_bytes,omitempty"`
	Peak     int             `json:"peak_request_json_bytes,omitempty"`
	Latest   int             `json:"latest_measured_request_json_bytes,omitempty"`
	Adjacent *ContextChanges `json:"adjacent_json_changes,omitempty"`
	Advice   []ContextAdvice `json:"advice,omitempty"`
}

type ContextParts struct {
	Instructions int64 `json:"instructions"`
	Tools        int64 `json:"tools"`
	Messages     int64 `json:"messages"`
	Results      int64 `json:"results"`
	Other        int64 `json:"other"`
}

type ContextChanges struct {
	Compared  int           `json:"compared"`
	Increases int           `json:"increases"`
	Decreases int           `json:"decreases"`
	Rise      *ContextDelta `json:"largest_increase,omitempty"`
	Fall      *ContextDelta `json:"largest_decrease,omitempty"`
}

type ContextDelta struct {
	Bytes     int    `json:"bytes"`
	Part      string `json:"part,omitempty"`
	PartBytes int    `json:"part_bytes,omitempty"`
}

// Copy only signed counts and a unique, same-direction part. The sample
// index links to local history and must never cross the MCP boundary.
func contextDelta(d *requestshape.Change) *ContextDelta {
	if d == nil {
		return nil
	}
	out := &ContextDelta{Bytes: d.Delta}
	switch d.Part {
	case "instructions", "tools", "messages", "results", "other":
		if d.Delta > 0 && d.PartDelta > 0 || d.Delta < 0 && d.PartDelta < 0 {
			out.Part, out.PartBytes = d.Part, d.PartDelta
		}
	}
	return out
}

func contextSummary(r store.ContextReport) *Context {
	p := r.Profile
	if p.Requests == 0 {
		return nil
	}
	c := &Context{Requests: p.Requests, Measured: p.Measured, Invalid: p.Invalid, Legacy: p.Legacy}
	// Repeated results are measured independently of the JSON partition.
	c.Advice = contextAdvice(r)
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
	if g := r.Growth; g.Compared > 0 {
		c.Adjacent = &ContextChanges{
			Compared: g.Compared, Increases: g.Increases, Decreases: g.Decreases,
			Rise: contextDelta(g.Rise), Fall: contextDelta(g.Fall),
		}
	}
	return c
}
