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
	Task             string
	Repeat           int
	MediumID, HighID string
	Comparison       local.Comparison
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
	if (r.State == Completed) != (v.Status == local.Passed) {
		return "state_mismatch"
	}
	if v.Status != local.Passed && v.Status != local.Failed {
		return string(v.Status)
	}
	return ""
}
func issue(c Config, r Result, wall int64) string {
	if gap := evaluationGap(c, r, wall); gap != "" {
		return gap
	}
	if c.Mode == "mock" {
		return "no_wire_in_mock"
	}
	return r.Generation.Trace.Gap(c, r.Trial)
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
	s := Summary{Planned: len(p.Trials), CostSource: "unknown"}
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
			verified := evaluationGap(p.Config, r, *e.ElapsedNS) == "" && local.CompareRuns(*v, *v).Confidence == local.Comparable
			if verified {
				k := t.Task + ":" + v.PatchSHA256
				if before, ok := checks[k]; ok && !maps.Equal(before, v.Checks) {
					unstable[k] = true
				}
				checks[k] = v.Checks
			}
			if verified && r.State == Completed {
				s.Passed++
				group.Passed++
			} else if r.State == Failed {
				s.Failed++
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
	s.Executed = s.Planned - s.Unstarted
	for i := 0; i < len(e.Results); i += 2 {
		a, b := e.Results[i], e.Results[i+1]
		if a.Trial.Effort == "high" {
			a, b = b, a
		}
		diff := local.Comparison{Confidence: local.Unknown}
		for _, r := range []Result{a, b} {
			if unstable[r.Trial.Task+":"+r.Generation.SHA256] {
				diff.Reasons = append(diff.Reasons, "same_patch_inconsistent")
			} else if reason := issue(p.Config, r, *e.ElapsedNS); reason != "" {
				diff.Reasons = append(diff.Reasons, r.Trial.Effort+" "+reason)
			}
		}
		if len(diff.Reasons) == 0 {
			diff = local.CompareRuns(*a.Evaluation, *b.Evaluation)
		}
		if diff.Confidence == local.Comparable {
			s.Comparable += 2
		}
		s.Pairs = append(s.Pairs, Pair{a.Trial.Task, a.Trial.Repeat, a.Trial.ID, b.Trial.ID, diff})
	}
	return Report{1, e, s}, nil
}
