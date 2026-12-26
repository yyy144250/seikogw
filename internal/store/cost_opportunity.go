package store

// CostOpportunity links to one example in the reviewed snapshot. For tool
// results Hits and Bytes count only repeated copies of that example. For
// pairs Hits and Samples describe all comparisons of the selected kind.
// None of these measurements represents recoverable tokens or money.
type CostOpportunity struct {
	Kind, ID, PreviousID, Part string
	DeltaBytes                 int
	Hits, Samples              int64
	Before, After, Bytes       int64
	BeforeRate, AfterRate      float64
	Partial                    bool
}

func chooseOpportunity(findings []SessionFinding, c Carriage) *CostOpportunity {
	// Prefer directly observed duplicate JSON over changes in metering.
	// Small or conflicting results never qualify by adding unrelated tools.
	if c.SampleBytes >= 4<<10 && c.SampleCount > 0 &&
		c.FirstID != "" && c.RepeatID != "" && c.FirstID != c.RepeatID {
		return &CostOpportunity{
			Kind: "tool_carry", ID: c.RepeatID, PreviousID: c.FirstID,
			Hits: int64(c.SampleCount), Bytes: c.SampleBytes, Partial: c.Partial,
		}
	}

	// sessionObservations.compare applies the thresholds and keeps the
	// strongest example per kind. Input growth takes precedence because a
	// change in cache reads alone does not explain why the cache changed.
	for _, kind := range []string{"input_growth", "cache_drop"} {
		for _, f := range findings {
			if f.Kind != kind || f.Hits <= 0 || f.Samples < f.Hits ||
				f.ID == "" || f.PreviousID == "" || f.ID == f.PreviousID {
				continue
			}
			o := &CostOpportunity{
				Kind: kind, ID: f.ID, PreviousID: f.PreviousID,
				Hits: f.Hits, Samples: f.Samples, Before: f.Before, After: f.After,
				BeforeRate: f.BeforeRate, AfterRate: f.AfterRate,
			}
			switch f.Part {
			case "instructions", "tools", "messages", "results":
				o.Part, o.DeltaBytes = f.Part, f.DeltaBytes
			}
			return o
		}
	}
	return nil
}
