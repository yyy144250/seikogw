package apptrace

import (
	"math"
	"strings"
	"testing"
	"time"
)

const valid = `{"version":1,"app":"review-agent","environment":"demo","name":"审查 MR","traceId":"00112233445566778899aabbccddeeff","status":"error","startedAt":1700000000000,"durationMs":4,"spans":[{"id":"0000000000000002","parentId":"0000000000000001","name":"api","kind":"model","model":"org/model","provider":"local","status":"ok","startMs":0,"durationMs":4,"usage":{"input":20,"output":0,"cached":3}},{"id":"0000000000000001","name":"run","kind":"step","status":"ok","startMs":0,"durationMs":4}]}`

func TestWire(t *testing.T) {
	now := time.UnixMilli(1700000000010)
	r, err := Decode([]byte(valid), now)
	if err != nil || r.Status != "error" || r.Spans[0].Usage.Output != 0 || r.Spans[0].Usage.Reasoning != nil {
		t.Fatal(r, err)
	}
	for _, change := range [][2]string{
		{`"version":1`, `"version":2`}, {`"version":1`, `"version":1,"Version":1`},
		{`"output":0`, `"output":null`}, {`"output":0,`, ``}, {`"cached":3`, `"cached":21`},
		{`"input":20`, `"input":0,"input":20`}, {`"input":20`, `"input":20,"prompt":"private"`},
		{`"startMs":0,`, ``}, {`"startMs":0`, `"startMs":1`}, {`"startMs":0`, `"startMs":9223372036854775807`},
		{`"name":"run"`, `"name":"run","usage":{"input":0,"output":0}`},
		{`"name":"run"`, `"name":"run","parentId":"0000000000000002"`},
		{`"id":"0000000000000001"`, `"id":"0000000000000002"`},
		{`"id":"0000000000000001"`, `"id":"0000000000000003"`},
		{"org/model", "/Users/private"}, {"review-agent", "sk-secret"}, {"审查 MR", "Authorization: Bearer value"}, {"审查 MR", strings.Repeat("c", 64)}, {"审查 MR", "../file"},
		{"review-agent", "review_sk-secret"}, {"审查 MR", "review_Bearer value"}, {"org/model", "model_sk-private"},
		{"1700000000000", "1800000000000"}, {"org/model", "https://a"},
	} {
		if _, err := Decode([]byte(strings.Replace(valid, change[0], change[1], 1)), now); err == nil {
			t.Errorf("accepted %q", change)
		}
	}
}
func TestCostEvidence(t *testing.T) {
	p := Price{2, 1, 4}
	cache, reason := int64(400), int64(80)
	u := &Usage{1000, 100, &cache, &reason}
	if got := p.Estimate(u); got == nil || *got != 0.002 {
		t.Fatal(got)
	}
	u.Cached = nil
	if p.Estimate(u) != nil || p.Estimate(nil) != nil {
		t.Fatal("missing cache or usage was priced")
	}
	p.Cached = p.Input
	if got := p.Estimate(u); got == nil || *got != 0.0024 {
		t.Fatal(got)
	}
	if got := p.Estimate(&Usage{}); got == nil || *got != 0 {
		t.Fatal(got)
	}
	p.Input = math.NaN()
	if p.Valid() {
		t.Fatal("NaN")
	}
}
