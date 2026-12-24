package experiment

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/yyy144250/seikogw/internal/bench/local"
	"slices"
	"strings"
)

// Decode reads only primary evidence. Imported summaries never participate in decisions.
func Decode(data []byte) (Report, error) {
	var f struct {
		Version    int
		Experiment Experiment
	}
	if len(data) > 4<<20 || json.Unmarshal(data, &f) != nil || f.Version != 1 {
		return Report{}, errors.New("需要 4 MiB 以内的 v1 实验报告，字段或版本无效")
	}
	return Summarize(f.Experiment)
}

type audit struct {
	generations, evaluations map[string]int
}

func indexRuns(e Experiment) audit {
	a := audit{map[string]int{}, map[string]int{}}
	for _, r := range e.Results {
		if r.State == Planned {
			continue
		}
		a.generations[r.Generation.ID]++
		if v := r.Evaluation; v != nil {
			a.evaluations[v.ID]++
			a.evaluations[v.Started.UTC().String()]++
		}
	}
	return a
}
func (a audit) identity(r Result) string {
	g, v := r.Generation, r.Evaluation
	if !label.MatchString(g.ID) || g.TrialID != r.Trial.ID || a.generations[g.ID] != 1 {
		return "generation_identity"
	}
	if v != nil && (!label.MatchString(v.ID) || v.TrialID != g.TrialID || v.GenerationID != g.ID || a.evaluations[v.ID] != 1) {
		return "evaluation_identity"
	}
	return ""
}

// Check against the exact file set in the built-in, reviewed patch.
func matchesFiles(v *local.Run, patch []byte) bool {
	var files []string
	for line := range strings.SplitSeq(string(patch), "\n") {
		if strings.HasPrefix(line, "diff --git ") {
			files = append(files, strings.TrimPrefix(strings.Fields(line)[3], "b/"))
		}
	}
	slices.Sort(files)
	return len(files) > 0 && slices.Equal(files, v.Changed)
}

func countable(c Config, r Result) bool {
	tr := r.Generation.Trace
	if r.State == Planned || c.Mode == "mock" || tr == nil || tr.TrialID != r.Trial.ID || tr.Accepted != len(tr.Requests) || tr.Accepted > c.RequestLimit || r.ConfigDigest != configDigest(c, r.Trial) {
		return false
	}
	for _, q := range tr.Requests {
		if q.Attempts < 1 || q.Attempts > 2 || q.Attempts != len(q.Wire.Attempts) {
			return false
		}
	}
	return true
}

func path(tr *Evidence) string {
	var b strings.Builder
	for _, q := range tr.Requests {
		for _, a := range q.Wire.Attempts {
			fmt.Fprint(&b, a.Protocol, a.Status)
		}
	}
	return b.String()
}

func comparePair(e Experiment, a, b Result, unstable map[string]bool, gaps map[string]string) Pair {
	p := Pair{Task: a.Trial.Task, Repeat: a.Trial.Repeat, MediumID: a.Trial.ID, HighID: b.Trial.ID, Timing: "descriptive_only", Cost: "unknown", Metering: "complete"}
	p.Engineering.Confidence = local.Unknown
	c := e.Plan.Config
	for _, r := range []Result{a, b} {
		gap := gaps[r.Trial.ID]
		if unstable[r.Trial.Task+":"+r.Generation.SHA256] {
			gap = "same_patch_inconsistent"
		}
		if gap != "" {
			p.Engineering.Reasons = append(p.Engineering.Reasons, r.Trial.Effort+" "+gap)
			p.Timing = "unknown"
		}
		tr := r.Generation.Trace
		if r.State == Planned {
			p.GenerationGaps = append(p.GenerationGaps, r.Trial.Effort+" planned")
		} else if c.Mode == "mock" {
			p.GenerationGaps = []string{"no_wire_in_mock"}
		} else if g := tr.Gap(c, r.Trial); g != "" {
			p.GenerationGaps = append(p.GenerationGaps, r.Trial.Effort+" "+g)
		}
		if !countable(c, r) || len(tr.Requests) == 0 || tr.Truncated {
			p.Metering = "unknown"
		} else {
			for _, q := range tr.Requests {
				if q.Wire.Truncated || !q.Usage.Known() {
					p.Metering = "unknown"
				}
			}
		}
	}
	if len(p.Engineering.Reasons) == 0 {
		p.Engineering = local.CompareRuns(*a.Evaluation, *b.Evaluation)
	}
	if len(p.GenerationGaps) == 0 && path(a.Generation.Trace) != path(b.Generation.Trace) {
		p.GenerationGaps = append(p.GenerationGaps, "protocol_path_differs")
	}
	if e.Identity == 0 {
		p.GenerationGaps = append(p.GenerationGaps, "legacy_identity_unknown")
	}
	if p.Engineering.Confidence != local.Comparable {
		p.Timing = "unknown"
	}
	p.Comparison = p.Engineering
	if len(p.GenerationGaps) > 0 {
		p.Comparison = local.Comparison{Confidence: local.Unknown, Reasons: append(slices.Clone(p.Engineering.Reasons), p.GenerationGaps...)}
	}
	return p
}
