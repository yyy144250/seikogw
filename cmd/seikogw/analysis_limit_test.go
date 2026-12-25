package main

import (
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/brief"
	models "github.com/yyy144250/seikogw/internal/catalog"
	"github.com/yyy144250/seikogw/internal/localfile"
)

const uncappedAnalysisEntry = "api/1/1/small"

func TestAnalysisOutputLimits(t *testing.T) {
	for capacity, want := range map[int][]int{
		0:     {1024, 2048, 4096, 8192, 16384},
		512:   {512},
		1024:  {1024},
		1500:  {1024, 1500},
		4096:  {1024, 2048, 4096},
		6000:  {1024, 2048, 4096, 6000},
		65536: {1024, 2048, 4096, 8192, 16384},
	} {
		if got := analysisOutputLimits(capacity); !slices.Equal(got, want) {
			t.Errorf("capacity %d: got %v, want %v", capacity, got, want)
		}
	}
}

func TestAnalysisSelectedLimit(t *testing.T) {
	var calls atomic.Int32
	d, _ := analysisFixture(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var got struct {
			MaxTokens int `json:"max_tokens"`
		}
		if json.NewDecoder(r.Body).Decode(&got) != nil || got.MaxTokens != 8192 {
			t.Errorf("sent max_tokens %d", got.MaxTokens)
		}
		io.WriteString(w, strings.Replace(analysisGood, `"completion_tokens":3`, `"completion_tokens":4097`, 1))
	})
	src := seedAnalysis(t)
	targets, err := d.AnalysisTargets()
	if err != nil || len(targets) != 2 {
		t.Fatal(err, targets)
	}
	old, err := d.PrepareAnalysis(src, brief.Options{}, uncappedAnalysisEntry)
	if err != nil || old.OutputLimit != 1024 {
		t.Fatal("legacy authorization", err, old.OutputLimit)
	}
	plan, err := d.PrepareAnalysisWithLimit(src, brief.Options{}, uncappedAnalysisEntry, 8192)
	if err != nil || plan.OutputLimit != 8192 || plan.Target.MaxOutput != 4096 || !reflect.DeepEqual(plan.Target, targets[0]) {
		t.Fatal("selected limit", err, plan.OutputLimit, plan.Target)
	}
	if _, err = d.ConfirmAnalysis(old.ID); err != errAnalysisExpired || calls.Load() != 0 {
		t.Fatal("superseded preview", err, calls.Load())
	}
	r, err := d.ConfirmAnalysis(plan.ID)
	if err != nil || r.Answer == "" || r.Output == nil || *r.Output != 4097 {
		t.Fatal("reply within selected limit", err, r.Notice)
	}
	if _, err = d.ConfirmAnalysis(plan.ID); err != errAnalysisExpired || calls.Load() != 1 {
		t.Fatal("repeated confirmation", err, calls.Load())
	}
}

func TestAnalysisLimitAuthorization(t *testing.T) {
	d, _ := analysisFixture(t, func(http.ResponseWriter, *http.Request) { t.Error("unauthorized request") })
	src := seedAnalysis(t)
	for _, n := range []int{-1, 0, 1234, 16385} {
		if _, err := d.PrepareAnalysisWithLimit(src, brief.Options{}, uncappedAnalysisEntry, n); err != errAnalysisLimit {
			t.Error(n, err)
		}
	}
	if _, err := d.PrepareAnalysisWithLimit(src, brief.Options{}, analysisEntry, 1024); err != errAnalysisLimit {
		t.Error("model capacity ignored", err)
	}
	if _, err := d.PrepareAnalysisWithLimit(src, brief.Options{}, "api/1/1/hidden", 4096); err != errAnalysisChanged {
		t.Error("hidden model", err)
	}
	plan, err := d.PrepareAnalysisWithLimit(src, brief.Options{}, analysisEntry, 512)
	if err != nil || plan.OutputLimit != 512 {
		t.Fatal(err, plan.OutputLimit)
	}
	d.analysis.pending.expires = time.Now().Add(-time.Second)
	if _, err = d.ConfirmAnalysis(plan.ID); err != errAnalysisExpired {
		t.Fatal("expired authorization", err)
	}
	// 即使可选档位与默认值未变，目录更新了模型能力也需要重新确认。
	i, path, err := readIndex()
	if err != nil {
		t.Fatal(err)
	}
	for _, capacity := range []int{32768, 2048} {
		plan, err = d.PrepareAnalysisWithLimit(src, brief.Options{}, uncappedAnalysisEntry, 4096)
		if err != nil {
			t.Fatal(err)
		}
		i.Details["api/1/1"] = map[string]models.Metadata{"small": {MaxOutput: capacity}}
		if err = localfile.Write(path, i); err != nil {
			t.Fatal(err)
		}
		if _, err = d.ConfirmAnalysis(plan.ID); err != errAnalysisChanged {
			t.Fatal("capacity changed", capacity, err)
		}
		if _, err = d.ConfirmAnalysis(plan.ID); err != errAnalysisExpired {
			t.Fatal("reused rejected authorization", err)
		}
	}
}
