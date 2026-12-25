package metering

import (
	"math"
	"slices"

	"github.com/yyy144250/seikogw/internal/insight"
)

// DensityWindow consumes the same newest-first stream as Usage. Retain only
// outstanding page rows, with at most twenty earlier observations per row.
type DensityWindow struct {
	pending map[densityKey][]*densityTarget
	alerts  map[string]DensityAlert
}

type DensityAlert struct {
	Samples int
	Ratio   float64
}

type densityKey struct {
	provider                                                         int64
	source, account, target, client, protocol, path, purpose, device string
	builtin                                                          bool
}

type densityTarget struct {
	id          string
	at          int64
	size, input float64
	history     []float64
}

func (d *DensityWindow) Observe(e *insight.Event, visible bool) {
	if !visible && len(d.pending) == 0 {
		return
	}
	a, s := e.Audit, e.Adapted
	if a == nil || a.Invalid || a.TotalMismatch || !e.Known || e.Input <= 0 ||
		s == nil || s.Total < 4096 || s.Tools != 0 || s.Results != 0 ||
		e.RelayOnly || e.Path == "" || e.Path == "local" || e.Client == "" || e.Provider == 0 ||
		e.AccountRef == "" || e.Upstream == "" || e.Protocol == "" || e.Purpose == "" || e.Purpose == "unknown" ||
		e.StreamEnd == "" || e.Result() != "success" {
		return
	}
	k := densityKey{e.Provider, e.SourceKind, e.AccountRef, e.Upstream, e.Client, e.Protocol, e.Path, e.Purpose, e.OriginDevice, e.CodexBuiltin}
	size, input := float64(s.Total), float64(e.Input)
	pending := d.pending[k]
	kept := pending[:0]
	for _, t := range pending {
		if e.At < t.at && math.Abs(size-t.size) <= t.size*.1 {
			t.history = append(t.history, input/size)
		}
		if len(t.history) == 20 {
			d.evaluate(t)
		} else {
			kept = append(kept, t)
		}
	}
	if visible {
		if d.pending == nil {
			d.pending = make(map[densityKey][]*densityTarget)
		}
		kept = append(kept, &densityTarget{id: e.ID, at: e.At, size: size, input: input})
	}
	if len(kept) == 0 {
		delete(d.pending, k)
	} else {
		d.pending[k] = kept
	}
}

func (d *DensityWindow) evaluate(t *densityTarget) {
	n := len(t.history)
	if n < 8 {
		return
	}
	slices.Sort(t.history)
	median := (t.history[(n-1)/2] + t.history[n/2]) / 2
	expected := median * t.size
	if t.input >= expected*2 && t.input-expected >= 1024 {
		if d.alerts == nil {
			d.alerts = make(map[string]DensityAlert)
		}
		d.alerts[t.id] = DensityAlert{Samples: n, Ratio: t.input / expected}
	}
}

func (d *DensityWindow) Alerts() map[string]DensityAlert {
	for _, targets := range d.pending {
		for _, t := range targets {
			d.evaluate(t)
		}
	}
	return d.alerts
}
