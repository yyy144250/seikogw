package local

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"github.com/yyy144250/seikogw/internal/bench"
)

// Conditions identify the inputs held constant when comparing correctness.
// Timing is descriptive only: the host and build caches can be shared.
type Conditions struct {
	TaskID         string `json:"taskId"`
	TaskRevision   int    `json:"taskRevision"`
	Base           string `json:"base"`
	SourceSHA256   string `json:"sourceSha256"`
	RuleRevision   int    `json:"ruleRevision"`
	RulesSHA256    string `json:"rulesSha256"`
	Toolchain      string `json:"toolchain"`
	Policy         string `json:"policy"`
	TimeoutSeconds int    `json:"timeoutSeconds"`
	Evidence       string `json:"evidence"`
}
type Run struct {
	ID           string     `json:"id,omitempty"`
	TrialID      string     `json:"trialId,omitempty"`
	GenerationID string     `json:"generationId,omitempty"`
	Version      int        `json:"version"`
	Conditions   Conditions `json:"conditions"`
	Candidate    string     `json:"candidate"`
	PatchSHA256  string     `json:"patchSha256"`
	Started      time.Time  `json:"started"`
	Finished     time.Time  `json:"finished"`
	ElapsedNS    int64      `json:"elapsedNs"`
	Assertions   []string   `json:"assertions"`
	Outcome
}

func fingerprint(v any) string {
	// Only used with strings, slices and JSON-safe manifests (sorted map keys).
	data, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return digest(data)
}

func (s Snapshot) Record(ctx context.Context, c Candidate) Run {
	e := s.exercise
	t := e.Task
	cond := Conditions{
		TaskID: t.ID, TaskRevision: t.Revision, Base: t.Base, SourceSHA256: fingerprint(s.files),
		RuleRevision: t.Acceptance.Revision, RulesSHA256: fingerprint(e),
		TimeoutSeconds: t.TimeoutSeconds, Policy: policy,
		Evidence: evidence,
	}
	start := time.Now()
	out := s.Execute(ctx, c)
	end := time.Now()
	cond.Toolchain = out.toolchain
	return Run{Version: 1, Conditions: cond, Candidate: c.Name, PatchSHA256: digest(c.patch),
		Started: start.UTC(), Finished: end.UTC(), ElapsedNS: end.Sub(start).Nanoseconds(),
		Assertions: slices.Clone(e.Suite.Tests), Outcome: out}
}

type Confidence string

const (
	Comparable Confidence = "comparable"
	Different  Confidence = "different_conditions"
	Unknown    Confidence = "insufficient_evidence"
)

type Comparison struct {
	Confidence Confidence    `json:"comparability"`
	Reasons    []string      `json:"reasons,omitempty"`
	Diff       *bench.Report `json:"diff,omitempty"`
}

func (r Run) complete() bool {
	c := r.Conditions
	if r.Version != 1 || r.Candidate == "" || len(r.PatchSHA256) != 64 || r.Started.IsZero() || r.Finished.Before(r.Started) || r.ElapsedNS < 0 ||
		c.TaskID == "" || c.TaskRevision < 1 || len(c.Base) != 40 || len(c.SourceSHA256) != 64 || c.RuleRevision < 1 || len(c.RulesSHA256) != 64 ||
		c.Toolchain == "" || c.Policy == "" || c.TimeoutSeconds < 1 || c.Evidence == "" || len(r.Assertions) == 0 || len(r.Assertions) != len(r.Checks) {
		return false
	}
	seen := map[string]bool{}
	expected := Passed
	for _, test := range r.Assertions {
		ok, found := r.Checks[test]
		if !found || test == "" || seen[test] {
			return false
		}
		seen[test] = true
		if !ok {
			expected = Failed
		}
	}
	return r.Status == expected && r.trustedDefinition()
}

// CompareRuns never promotes an unversioned pair of legacy logs to a verified experiment.
func CompareRuns(a, b Run) Comparison {
	var gaps []string
	for _, r := range []Run{a, b} {
		if !r.complete() {
			gaps = append(gaps, r.Candidate+" 缺少完整实验条件或断言 · "+string(r.Status))
		}
	}
	if len(gaps) > 0 {
		return Comparison{Confidence: Unknown, Reasons: gaps}
	}
	x, y := a.Conditions, b.Conditions
	if x.TaskID != y.TaskID || x.TaskRevision != y.TaskRevision {
		gaps = append(gaps, "任务或版本")
	}
	if x.Base != y.Base || x.SourceSHA256 != y.SourceSHA256 {
		gaps = append(gaps, "起始源码")
	}
	if x.RuleRevision != y.RuleRevision || x.RulesSHA256 != y.RulesSHA256 || !slices.Equal(a.Assertions, b.Assertions) {
		gaps = append(gaps, "验收规则")
	}
	if x.Toolchain != y.Toolchain {
		gaps = append(gaps, "工具链或运行平台")
	}
	if x.Policy != y.Policy || x.TimeoutSeconds != y.TimeoutSeconds || x.Evidence != y.Evidence {
		gaps = append(gaps, "运行限制或证据来源")
	}
	if len(gaps) > 0 {
		return Comparison{Confidence: Different, Reasons: gaps}
	}
	diff := bench.Diff(a.Assertions, a.Checks, b.Checks)
	return Comparison{Confidence: Comparable, Diff: &diff}
}
