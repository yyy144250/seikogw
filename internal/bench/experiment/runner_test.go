package experiment

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"
)

type generate func(context.Context, Input) Generation

func (f generate) Generate(ctx context.Context, in Input) Generation { return f(ctx, in) }

func history(t *testing.T) {
	b, _ := exec.Command("git", "rev-parse", "--is-shallow-repository").Output()
	if strings.TrimSpace(string(b)) == "true" {
		t.Skip("requires history")
	}
}

func TestWorkers(t *testing.T) {
	history(t)
	p := example(t)
	var mu sync.Mutex
	dirs := map[string]bool{}
	n, max := 0, 0
	r := generate(func(ctx context.Context, in Input) Generation {
		mu.Lock()
		if dirs[in.Directory] {
			t.Error("reused directory")
		}
		dirs[in.Directory] = true
		n++
		if n > max {
			max = n
		}
		mu.Unlock()
		time.Sleep(20 * time.Millisecond)
		mu.Lock()
		n--
		mu.Unlock()
		if in.Trial.Effort == "high" {
			return Generation{Patch: []byte("diff --git a/foo b/foo\n@@ -0,0 +1 @@\n+unreviewed\n")}
		}
		return Generation{Patch: []byte("bad")}
	})
	exp, err := Execute(t.Context(), "../../..", p, r)
	if err != nil || max > 2 || len(dirs) != 12 {
		t.Fatal(err, max, len(dirs))
	}
	for _, res := range exp.Results {
		if res.Evaluation != nil || res.Generation.Patch != nil || res.Trial.Effort == "high" && res.State != Review || res.Trial.Effort == "medium" && res.Generation.Problem != "invalid_patch" {
			t.Fatal(res)
		}
	}
	for path := range dirs {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatal("cleanup")
		}
	}
}
func TestCancel(t *testing.T) {
	history(t)
	p := example(t)
	p.Config.Parallel = 1
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	r := generate(func(context.Context, Input) Generation { cancel(); return Generation{} })
	exp, err := Execute(ctx, "../../..", p, r)
	if err != nil || exp.Results[0].State != Canceled || exp.Results[1].State != Planned {
		t.Fatal(err, exp.Results[0])
	}
	p.Config.TimeoutSeconds = 1
	wait := generate(func(ctx context.Context, _ Input) Generation { <-ctx.Done(); return Generation{} })
	if got := executeOne(t.Context(), "../../..", p.Config, p.Trials[0], wait); got.State != Timeout {
		t.Fatal(got)
	}
}
func TestFixed(t *testing.T) {
	history(t)
	p := example(t)
	p.Config.Mode = "mock"
	got := executeOne(t.Context(), "../../..", p.Config, p.Trials[0], Mock{})
	if got.State != Completed || got.Generation.SHA256 != got.Evaluation.PatchSHA256 || got.Generation.ElapsedNS == nil {
		t.Fatal(got)
	}
}
