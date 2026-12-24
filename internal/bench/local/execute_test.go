package local

import (
	"context"
	"github.com/yyy144250/seikogw/internal/bench"
	"testing"
	"time"
)

func TestAcceptance(t *testing.T) {
	s := fixture(t, "stream-format")
	for _, name := range []string{"partial", "fixed"} {
		c, err := s.Candidate(name)
		if err != nil {
			t.Fatal(err)
		}
		out := s.Execute(t.Context(), c)
		n := 0
		for _, ok := range out.Checks {
			if ok {
				n++
			}
		}
		t.Log(name, out.Status, n, len(out.Checks), out.Hint)
		if len(out.Checks) != 10 || name == "fixed" && (out.Status != Passed || n != 10) || name == "partial" && (out.Status != Failed || n == 0) {
			t.Fatal(out)
		}
	}
}
func TestStops(t *testing.T) {
	s := fixture(t, "stream-format")
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	expired, stop := context.WithDeadline(t.Context(), time.Now().Add(-time.Hour))
	defer stop()
	c, _ := s.Candidate("fixed")
	for ctx, want := range map[context.Context]Status{expired: Timeout, canceled: Canceled} {
		if got := s.Execute(ctx, c); got.Status != want {
			t.Fatal(got)
		}
	}
	if got := s.Execute(t.Context(), Candidate{patch: []byte("broken")}); got.Status != PatchError {
		t.Fatal(got)
	}
	s.exercise.Acceptance = []byte("broken")
	if got := s.Execute(t.Context(), c); got.Status != BuildError {
		t.Fatal(got)
	}
}
func TestEvidence(t *testing.T) {
	suite := bench.Suite{Version: 1, Package: "p", Tests: []string{"a"}}
	data := []byte(`{"Package":"p","Test":"a","Action":"pass"}{"Package":"p","Action":"pass"}`)
	if score(suite, data, false).Status != Incomplete || score(suite, data[:22], true).Status != Incomplete || !unavailable([]byte("module lookup disabled by GOPROXY=off")) {
		t.Fatal("invalid evidence")
	}
}

func TestEnvironmentIsNotFailure(t *testing.T) {
	s := fixture(t, "stream-format")
	t.Setenv("PATH", t.TempDir())
	if got := s.Execute(t.Context(), Candidate{}); got.Status != Environment || got.Checks != nil {
		t.Fatal(got)
	}
}

func TestTestFileCannotBeChanged(t *testing.T) {
	s := fixture(t, "stream-format")
	bad := Candidate{patch: []byte("diff --git a/internal/server/extra_test.go b/internal/server/extra_test.go\nnew file mode 100644\n--- /dev/null\n+++ b/internal/server/extra_test.go\n@@ -0,0 +1 @@\n+package server\n")}
	if got := s.Execute(t.Context(), bad); got.Status != Protected {
		t.Fatal(got)
	}
}
