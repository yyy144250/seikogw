package main

import (
	"bytes"
	"errors"
	"github.com/yyy144250/seikogw/internal/evaluation"
	"github.com/yyy144250/seikogw/internal/metering"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestAssessmentHistory(t *testing.T) {
	tempDB(t)
	for i, e := range []error{nil, evaluation.Incorrect, errors.New("private")} {
		if err := saveAssessment(1, "m", "工具参数", time.Now().Add(-time.Duration(i+1)*time.Hour), e); err != nil {
			t.Fatal(err)
		}
	}
	d := new(Desktop)
	report, err := d.ProviderHealth(1)
	if err != nil || len(report.Lines) != 1 || report.Lines[0].Current.Requests != 0 {
		t.Fatal(err, report)
	}
	checks := report.Lines[0].Checks
	if len(checks) != 3 || checks[0].State != "未完成" || checks[1].State != "未通过" || checks[2].State != "通过" {
		t.Fatal(checks)
	}
	p, _ := databasePath()
	path := p + ".evaluations.json"
	raw, _ := os.ReadFile(path)
	if bytes.Contains(raw, []byte("private")) {
		t.Fatal("error contents saved")
	}
	if err = os.WriteFile(path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	report = metering.HealthReport{}
	attachAssessments(&report)
	if report.AssessmentWarning == "" {
		t.Fatal("missing history warning")
	}
}

func TestAssessmentProbeHistory(t *testing.T) {
	tempDB(t)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"choices":[{"finish_reason":"length","message":{"content":"truncated"}}]}`)
	}))
	defer s.Close()
	t.Setenv("SEIKOGW_PROVIDER_CHECK", "dummy")
	cli(t, "", false, "provider", "add", "local", s.URL, "SEIKOGW_PROVIDER_CHECK")
	d := new(Desktop)
	if _, err := d.Probe(1, "sample", "结构化提取"); err == nil {
		t.Fatal("unexpected pass")
	}
	v, e := d.ProviderHealth(1)
	if e != nil || len(v.Lines) != 1 || len(v.Lines[0].Checks) != 1 || v.Lines[0].Checks[0].State != "未完成" {
		t.Fatal(v, e)
	}
}
