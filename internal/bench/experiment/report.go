package experiment

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"maps"

	"github.com/yyy144250/seikogw/internal/bench/local"
)

// Synthetic intentionally changes the canned patch to test the reporter.
// It must never be interpreted as an effect of effort.
func Sample(c Config, t Trial) string {
	if c.Mode == "synthetic" && (t.Effort == "medium") == (t.Repeat%2 == 1) {
		switch t.Task {
		case "stream-format":
			return "partial"
		case "stream-stop":
			return "length-only"
		case "reasoning-effort":
			return "hardcoded"
		}
	}
	return "fixed"
}
func configDigest(c Config, t Trial) string {
	b, _ := json.Marshal(struct {
		Config Config
		Trial  Trial
	}{c, t})
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

type Summary struct {
	Independent, Environment, Infrastructure, BuildFailed, EngineeringComparable, ExcludedTraces    int
	Warnings                                                                                        []string
	Issues                                                                                          map[string]string
	Planned, Executed, Passed, Failed, Canceled, Timeout, Review, Unstarted, Unverified, Comparable int
	Requests, Attempts, MissingUsage                                                                int
	ReportedTokens                                                                                  *int64
	CostUSD                                                                                         *float64
	CostSource                                                                                      string
	Groups                                                                                          []Group
	Pairs                                                                                           []Pair
}
type Group struct {
	Task, Effort, First string
	Passed, Planned     int
}
type Pair struct {
	Engineering            local.Comparison
	GenerationGaps         []string
	Timing, Cost, Metering string
	Task                   string
	Repeat                 int
	MediumID, HighID       string
	Comparison             local.Comparison
}
type Report struct {
	Version    int        `json:"version"`
	Experiment Experiment `json:"experiment"`
	Summary    Summary    `json:"summary"`
}

func evaluationGap(c Config, r Result, wall int64) string {
	g, v, t := r.Generation, r.Evaluation, r.Trial
	if g.Problem != "" {
		return g.Problem
	}
	if r.State != Completed && r.State != Failed {
		return string(r.State)
	}
	if r.ConfigDigest != configDigest(c, t) {
		return "config_mismatch"
	}
	if v == nil {
		return "missing_evaluation"
	}
	if g.ElapsedNS == nil || *g.ElapsedNS < 0 || *g.ElapsedNS > wall || v.ElapsedNS < 0 || v.ElapsedNS > wall-*g.ElapsedNS {
		return "invalid_duration"
	}
	if v.Conditions.TaskID != t.Task || v.Conditions.Base != t.Base || v.Conditions.TaskRevision != t.Revision || v.PatchSHA256 != g.SHA256 || v.Candidate != Sample(c, t) || g.SHA256 != fmt.Sprintf("%x", sha256.Sum256(Fixture(t.Task, v.Candidate))) {
		return "candidate_mismatch"
	}
	if !matchesFiles(v, Fixture(t.Task, v.Candidate)) {
		return "unexpected_files"
	}
	if (r.State == Completed) != (v.Status == local.Passed) {
		return "state_mismatch"
	}
	if v.Status != local.Passed && v.Status != local.Failed {
		return string(v.Status)
	}
	return ""
}

// Summarize replays the plan and computes pair comparisons from primary
// evidence. Never use the serialized summary as an input to a decision.
func Summarize(e Experiment) (Report, error) {
	p := e.Plan
	if err := p.Validate(); err != nil {
		return Report{}, err
	}
	if e.ElapsedNS == nil || *e.ElapsedNS < 0 || len(e.Results) != len(p.Trials) {
		return Report{}, errors.New("实验总耗时或轮次不完整")
	}
	if e.Identity != 0 && e.Identity != 1 {
		return Report{}, errors.New("身份格式未知")
	}
	idx := indexRuns(e)
	tools := map[string]bool{}
	s := Summary{Issues: map[string]string{}, Planned: len(p.Trials), CostSource: "unknown"}
	// Detect unstable checks across repeats too, even when each pair agrees.
	checks := map[string]map[string]bool{}
	unstable := map[string]bool{}
	groups := map[[2]string]int{}
	for i, r := range e.Results {
		t := r.Trial
		if t != p.Trials[i] {
			return Report{}, errors.New("轮次与计划不一致")
		}
		key := [2]string{t.Task, t.Effort}
		if _, ok := groups[key]; !ok {
			groups[key] = len(s.Groups)
			s.Groups = append(s.Groups, Group{Task: t.Task, Effort: t.Effort, First: string(r.State)})
		}
		group := &s.Groups[groups[key]]
		group.Planned++
		gap := evaluationGap(p.Config, r, *e.ElapsedNS)
		if r.State != Planned && e.Identity == 1 {
			if reason := idx.identity(r); reason != "" && r.Generation.ElapsedNS != nil {
				gap = reason
			} else if r.Generation.ElapsedNS != nil && *r.Generation.ElapsedNS >= 0 && *r.Generation.ElapsedNS <= *e.ElapsedNS && r.ConfigDigest == configDigest(p.Config, t) {
				s.Independent++
			}
		}
		if v := r.Evaluation; v != nil && idx.evaluations[v.Started.UTC().String()] > 1 {
			gap = "duplicated_evaluation"
		}
		if gap != "" {
			s.Issues[t.ID] = gap
		}
		switch r.State {
		case Planned:
			s.Unstarted++
		case Canceled:
			s.Canceled++
		case Timeout:
			s.Timeout++
		case Review:
			s.Review++
		case Completed, Failed:
			v := r.Evaluation
			verified := gap == "" && local.CompareRuns(*v, *v).Confidence == local.Comparable
			if !verified && gap == "" {
				s.Issues[t.ID] = "unverified_evaluation"
			}
			if verified {
				tools[v.Conditions.Toolchain] = true
				k := t.Task + ":" + v.PatchSHA256
				if before, ok := checks[k]; ok && !maps.Equal(before, v.Checks) {
					unstable[k] = true
				}
				checks[k] = v.Checks
			}
			if verified && r.State == Completed {
				s.Passed++
				group.Passed++
			} else if verified {
				s.Failed++
			} else if r.State == Failed && ((v != nil && v.Status == local.Environment) || r.Generation.Problem == "snapshot_unavailable") {
				s.Environment++
			} else if r.State == Failed && ((v != nil && v.Status == local.Infrastructure) || r.Generation.Problem == "cleanup_failed" || r.Generation.Problem == "workspace_unavailable") {
				s.Infrastructure++
			} else if r.State == Failed && v != nil && v.Status == local.BuildError {
				s.BuildFailed++
			} else {
				s.Unverified++
				if t.Repeat == 1 {
					group.First = "unverified"
				}
			}
		default:
			return Report{}, errors.New("未知或未结束的轮次状态")
		}
		if tr := r.Generation.Trace; tr != nil {
			if !countable(p.Config, r) {
				s.ExcludedTraces++
				continue
			}
			s.Requests += len(tr.Requests)
			for _, q := range tr.Requests {
				s.Attempts += q.Attempts
				if !q.Usage.Known() {
					s.MissingUsage++
					continue
				}
				if s.ReportedTokens == nil {
					s.ReportedTokens = new(int64)
				}
				*s.ReportedTokens += q.Usage.Input + q.Usage.Output
			}
		}
	}
	if e.Identity == 0 {
		s.Warnings = append(s.Warnings, "legacy_identity_unknown")
	}
	if len(tools) > 1 {
		s.Warnings = append(s.Warnings, "toolchain_drift")
	}
	s.Executed = s.Planned - s.Unstarted
	for i := 0; i < len(e.Results); i += 2 {
		a, b := e.Results[i], e.Results[i+1]
		if a.Trial.Effort == "high" {
			a, b = b, a
		}
		pair := comparePair(e, a, b, unstable, s.Issues)
		if pair.Engineering.Confidence == local.Comparable {
			s.EngineeringComparable += 2
		}
		if pair.Comparison.Confidence == local.Comparable {
			s.Comparable += 2
		}
		s.Pairs = append(s.Pairs, pair)
	}
	return Report{1, e, s}, nil
}
