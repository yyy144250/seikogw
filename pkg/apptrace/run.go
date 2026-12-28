// Package apptrace defines completed Agent runs. No gateway, database or UI
// dependency is needed to consume the versioned wire format.
package apptrace

import (
	"errors"
	"math"
	"regexp"
	"strings"
	"time"
)

const (
	Version   = 1
	MaxSpans  = 256
	MaxBytes  = 256 << 10
	maxTokens = 1_000_000_000
)

type Scope struct {
	App         string `json:"app"`
	Environment string `json:"environment"`
}
type Run struct {
	Scope
	Version    int    `json:"version"`
	TraceID    string `json:"traceId"`
	Name       string `json:"name"`
	Status     string `json:"status"`    // Business outcome, never inferred from HTTP or child spans.
	StartedAt  int64  `json:"startedAt"` // Unix milliseconds
	DurationMS int64  `json:"durationMs"`
	Dropped    int    `json:"dropped,omitempty"`
	Spans      []Span `json:"spans"`
}
type Span struct {
	ID         string `json:"id"`
	ParentID   string `json:"parentId,omitempty"`
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	Status     string `json:"status"`
	StartMS    int64  `json:"startMs"` // Offset from the run start
	DurationMS int64  `json:"durationMs"`
	Provider   string `json:"provider,omitempty"`
	Model      string `json:"model,omitempty"`
	RequestID  string `json:"requestId,omitempty"`
	Usage      *Usage `json:"usage,omitempty"`
}
type Usage struct {
	Input     int64  `json:"input"`
	Output    int64  `json:"output"`
	Cached    *int64 `json:"cached,omitempty"`
	Reasoning *int64 `json:"reasoning,omitempty"`
}

// Price is local configuration, in USD per million tokens. Reporters cannot set it.
type Price struct {
	Input  float64 `json:"input"`
	Cached float64 `json:"cached"`
	Output float64 `json:"output"`
}

func (p Price) Valid() bool {
	for _, n := range []float64{p.Input, p.Cached, p.Output} {
		if n < 0 || n > 1e6 || math.IsNaN(n) {
			return false
		}
	}
	return true
}

func (u *Usage) valid() bool {
	return u != nil && u.Input >= 0 && u.Output >= 0 && u.Input <= maxTokens && u.Output <= maxTokens &&
		(u.Cached == nil || *u.Cached >= 0 && *u.Cached <= u.Input) && (u.Reasoning == nil || *u.Reasoning >= 0 && *u.Reasoning <= u.Output)
}

// Estimate returns nil for missing evidence, including a missing cache split
// when different input prices would change the result.
func (p Price) Estimate(u *Usage) *float64 {
	if !p.Valid() || !u.valid() {
		return nil
	}
	var cache int64
	if u.Cached != nil {
		cache = *u.Cached
	} else if u.Input > 0 && p.Input != p.Cached {
		return nil
	}
	usd := (float64(u.Input-cache)*p.Input + float64(cache)*p.Cached + float64(u.Output)*p.Output) / 1e6
	return &usd
}

var (
	secret     = regexp.MustCompile(`(?i)(^|[^a-z0-9])(sk-|bearer |authorization:)|[0-9a-f]{64}`)
	identifier = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}$`)
	label      = regexp.MustCompile(`^[\p{L}\p{N}._:/ -]{1,96}$`)
	traceID    = regexp.MustCompile(`^[0-9a-f]{32}$`)
	spanID     = regexp.MustCompile(`^[0-9a-f]{16}$`)
	requestID  = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)
	ErrInvalid = errors.New("invalid application trace")
)

func ValidID(s string) bool { return identifier.MatchString(s) && !secret.MatchString(s) }
func (s Scope) Valid() bool { return ValidID(s.App) && ValidID(s.Environment) }
func ValidName(s string) bool {
	return label.MatchString(s) && s == strings.Trim(s, " /") && !strings.Contains(s, "..") && !strings.Contains(s, "//") && !strings.Contains(s, ":/") && !secret.MatchString(s)
}
func ValidStatus(s string) bool {
	return s == "ok" || s == "error" || s == "canceled" || s == "unknown"
}
func ValidTraceID(s string) bool { return traceID.MatchString(s) && strings.Trim(s, "0") != "" }
func (r Run) Validate(now time.Time) error {
	if r.Version != Version || !r.Scope.Valid() || !ValidTraceID(r.TraceID) || !ValidStatus(r.Status) || !ValidName(r.Name) ||
		r.StartedAt < 1577836800000 || r.StartedAt > now.Add(5*time.Minute).UnixMilli() || r.DurationMS < 0 || r.DurationMS > 86_400_000 ||
		r.Spans == nil || len(r.Spans) > MaxSpans || r.Dropped < 0 || r.Dropped > 1_000_000_000 {
		return ErrInvalid
	}
	parents := make(map[string]string, len(r.Spans))
	requests := map[string]bool{}
	for _, s := range r.Spans {
		_, duplicate := parents[s.ID]
		if duplicate || !spanID.MatchString(s.ID) || strings.Trim(s.ID, "0") == "" || !ValidName(s.Name) || !ValidStatus(s.Status) ||
			s.StartMS < 0 || s.DurationMS < 0 || s.StartMS > r.DurationMS || s.DurationMS > r.DurationMS-s.StartMS {
			return ErrInvalid
		}
		parents[s.ID] = s.ParentID
		switch s.Kind {
		case "model":
			if !ValidID(s.Provider) || !ValidName(s.Model) || s.Usage != nil && !s.Usage.valid() {
				return ErrInvalid
			}
			if s.RequestID != "" {
				if !requestID.MatchString(s.RequestID) || requests[s.RequestID] {
					return ErrInvalid
				}
				requests[s.RequestID] = true
			}
		case "tool", "step":
			if s.Provider != "" || s.Model != "" || s.RequestID != "" || s.Usage != nil {
				return ErrInvalid
			}
		default:
			return ErrInvalid
		}
	}
	// Parents need not arrive before their children. A valid chain reaches the
	// root in at most len(parents) hops; detection needs no recursive calls.
	for id := range parents {
		for hops := 0; id != ""; hops++ {
			parent, ok := parents[id]
			if !ok || hops >= len(parents) {
				return ErrInvalid
			}
			id = parent
		}
	}
	return nil
}
