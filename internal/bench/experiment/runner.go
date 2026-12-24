package experiment

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/yyy144250/seikogw/benchmarks"
	"github.com/yyy144250/seikogw/internal/bench"
	"github.com/yyy144250/seikogw/internal/bench/local"
)

const MaxPatch = 2 << 20

// Input deliberately omits test sources, reference patches and the host repo.
type Input struct {
	Trial            Trial
	Config           Config
	Directory, Brief string
	Editable         []string
}

type Runner interface {
	Generate(context.Context, Input) Generation
}
type Generation struct {
	ID        string    `json:"id,omitempty"`
	TrialID   string    `json:"trialId,omitempty"`
	Trace     *Evidence `json:"trace,omitempty"`
	Patch     []byte    `json:"-"`
	SHA256    string    `json:"sha256,omitempty"`
	ElapsedNS *int64    `json:"elapsedNs"`
	Problem   string    `json:"problem,omitempty"`
}
type State string

const (
	Planned    State = "planned"
	Preparing  State = "preparing"
	Generating State = "generating"
	Review     State = "awaiting_review"
	Evaluating State = "evaluating"
	Completed  State = "completed"
	Failed     State = "failed"
	Canceled   State = "canceled"
	Timeout    State = "timeout"
)

type Result struct {
	ConfigDigest string     `json:"configDigest"`
	Trial        Trial      `json:"trial"`
	State        State      `json:"state"`
	Generation   Generation `json:"generation"`
	Evaluation   *local.Run `json:"evaluation,omitempty"`
}
type Experiment struct {
	Identity  int        `json:"identity,omitempty"`
	Started   *time.Time `json:"started,omitempty"`
	Plan      Plan       `json:"plan"`
	Results   []Result   `json:"results"`
	ElapsedNS *int64     `json:"elapsedNs"`
}

type Mock struct{}

func (Mock) Generate(_ context.Context, in Input) Generation {
	return Generation{Patch: Fixture(in.Trial.Task, "fixed")}
}
func Fixture(task, name string) []byte {
	data, _ := benchmarks.Files.ReadFile(task + "/" + name + ".patch")
	return data
}

// Match bytes against this task's compiled samples. Never sign off on the
// caller's digest or use its path as an execution authorization.
func approved(s local.Snapshot, task string, data []byte) (local.Candidate, bool) {
	paths, _ := fs.Glob(benchmarks.Files, task+"/*.patch")
	for _, path := range paths {
		b, err := benchmarks.Files.ReadFile(path)
		if err == nil && bytes.Equal(data, b) {
			c, err := s.Candidate(strings.TrimSuffix(filepath.Base(path), ".patch"))
			return c, err == nil
		}
	}
	return local.Candidate{}, false
}

// Execute limits scheduling as well as in-flight work. Slots not claimed
// before cancellation stay planned, so the report preserves the denominator.
func Execute(ctx context.Context, repo string, p Plan, runner Runner) (Experiment, error) {
	return ExecuteWithProgress(ctx, repo, p, runner, nil)
}

// ExecuteWithProgress notifies the caller from worker goroutines. Each emitted
// result is immutable. An observer must synchronize its own storage.
func ExecuteWithProgress(ctx context.Context, repo string, p Plan, runner Runner, observe func(int, Result)) (Experiment, error) {
	if err := p.Validate(); err != nil {
		return Experiment{}, err
	}
	if runner == nil {
		return Experiment{}, errors.New("缺少执行器")
	}
	start := time.Now()
	utc := start.UTC()
	exp := Experiment{Identity: 1, Started: &utc, Plan: p, Results: make([]Result, len(p.Trials))}
	jobs := make(chan int, len(p.Trials))
	for i, t := range p.Trials {
		exp.Results[i] = Result{Trial: t, State: Planned}
		jobs <- i
	}
	close(jobs)
	var wg sync.WaitGroup
	for range p.Config.Parallel {
		wg.Go(func() {
			for i := range jobs {
				if ctx.Err() != nil {
					return
				}
				notify := func(r Result) {
					if observe != nil {
						observe(i, r)
					}
				}
				exp.Results[i] = executeObserved(ctx, repo, p.Config, p.Trials[i], runner, notify)
				notify(exp.Results[i])
			}
		})
	}
	wg.Wait()
	elapsed := time.Since(start).Nanoseconds()
	exp.ElapsedNS = &elapsed
	return exp, nil
}

func executeOne(parent context.Context, repo string, c Config, t Trial, runner Runner) Result {
	return executeObserved(parent, repo, c, t, runner, func(Result) {})
}
func executeObserved(parent context.Context, repo string, c Config, t Trial, runner Runner, notify func(Result)) (r Result) {
	ctx, cancel := context.WithTimeout(parent, time.Duration(c.TimeoutSeconds)*time.Second)
	defer cancel()
	r = Result{Trial: t, State: Preparing, ConfigDigest: configDigest(c, t)}
	notify(r)
	defer func() {
		switch ctx.Err() {
		case context.Canceled:
			r.State = Canceled
		case context.DeadlineExceeded:
			r.State = Timeout
		}
	}()
	stop := func(problem string) Result {
		r.State = Failed
		r.Generation.Problem = problem
		return r
	}
	s, err := local.Prepare(ctx, repo, t.Task)
	if err != nil {
		return stop("snapshot_unavailable")
	}
	root, err := os.MkdirTemp("", "seiko-trial-")
	if err != nil {
		return stop("workspace_unavailable")
	}
	defer func() {
		if os.RemoveAll(root) != nil {
			r.State = Failed
			r.Generation.Problem = "cleanup_failed"
		}
	}()
	dir := filepath.Join(root, "source")
	if s.Materialize(dir) != nil {
		return stop("workspace_unavailable")
	}
	e, err := bench.Load(benchmarks.Files, t.Task)
	if err != nil {
		return stop("exercise_unavailable")
	}
	r.State = Generating
	notify(r)
	start := time.Now()
	g := runner.Generate(ctx, Input{Trial: t, Config: c, Directory: dir, Brief: e.Task.Brief, Editable: e.Task.Editable})
	elapsed := time.Since(start).Nanoseconds()
	patch := g.Patch
	g.ID = rand.Text()
	g.TrialID = t.ID
	g.Patch = nil
	g.ElapsedNS = &elapsed
	r.Generation = g
	if ctx.Err() != nil || g.Problem != "" {
		return stop(g.Problem)
	}
	switch {
	case len(patch) > MaxPatch:
		return stop("too_large")
	case len(bytes.TrimSpace(patch)) == 0:
		return stop("no_change")
	case !bytes.HasPrefix(patch, []byte("diff --git ")) || !bytes.Contains(patch, []byte("\n@@ ")):
		return stop("invalid_patch")
	case !bytes.HasSuffix(patch, []byte("\n")):
		return stop("truncated")
	}
	r.Generation.SHA256 = fmt.Sprintf("%x", sha256.Sum256(patch))
	candidate, ok := approved(s, t.Task, patch)
	if !ok {
		r.State = Review
		return r
	}
	r.State = Evaluating
	notify(r)
	evaluation := s.Record(ctx, candidate)
	evaluation.ID = rand.Text()
	evaluation.GenerationID = g.ID
	evaluation.TrialID = t.ID
	r.Evaluation = &evaluation
	switch evaluation.Status {
	case local.Passed:
		r.State = Completed
	case local.Timeout:
		r.State = Timeout
	case local.Canceled:
		r.State = Canceled
	default:
		r.State = Failed
	}
	return r
}
