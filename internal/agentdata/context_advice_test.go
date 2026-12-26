package agentdata

import (
	"strings"
	"testing"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/requestshape"
	"github.com/yyy144250/seikogw/internal/store"
)

func TestAdviceWindows(t *testing.T) {
	day := store.Today(now).From
	event := func(id string, offset int64, size int) insight.Event {
		return insight.Event{ID: private + id, Session: private, At: day + offset, DurationMS: 1, Known: true, Input: 100,
			Inbound: &insight.Shape{Version: 1, Total: size + 2, Tools: size, Other: 2}}
	}
	r := New(seed(t, event("before", -10, 0), event("jump", 0, 20000),
		event("high", 10, 17000), event("still-high", 20, 15000)), false)
	list, err := r.Sessions(now)
	if err != nil || len(list.Top) != 1 {
		t.Fatal(list, err)
	}
	review, err := r.Review(list.Top[0].Ref)
	if err != nil {
		t.Fatal(err)
	}
	checkPrivate(t, list)
	checkPrivate(t, review)
	checkContext(t, list.Top[0].Context, "advice", `[
		{"kind":"recurring","target":"tools","suggested_action":"load_tools_on_demand","hits":3}
	]`)
	checkContext(t, review.Context, "advice", `[
		{"kind":"spike","target":"tools","suggested_action":"load_tools_on_demand","hits":1,"delta_json_bytes":20000,"trend":"sustained","followups":2},
		{"kind":"recurring","target":"tools","suggested_action":"load_tools_on_demand","hits":3}
	]`)
}

func TestAdviceIndependentEvidence(t *testing.T) {
	var r store.ContextReport
	r.Partial = true
	r.Repeated = []store.ToolCarrier{
		{Name: private, Repeats: 1, RepeatedBytes: 50000},
		{Name: private, FirstID: private, RepeatID: private, Repeats: 2, RepeatedBytes: 32768},
	}
	r.Coach = []store.ContextAdvice{{Kind: "carry", Target: "results", Carrier: 1}}
	for range 3 {
		r.Profile.Observe(private, nil)
	}
	checkContext(t, contextSummary(r), "advice", `[
		{"kind":"carry","target":"results","suggested_action":"limit_tool_output","hits":2,"repeated_result_bytes":32768,"partial":true}
	]`)
}

func TestAdviceAllowlist(t *testing.T) {
	var r store.ContextReport
	r.Profile.Observe(private, insight.Measure([]byte("{}")))
	r.Profile.Observe(private, insight.Measure([]byte("{}")))
	r.Repeated = []store.ToolCarrier{{Name: private, FirstID: private, RepeatID: private, Repeats: 3, RepeatedBytes: 50000}}
	r.Growth.Spikes = 1
	r.Growth.Spike = &requestshape.Spike{
		Change: requestshape.Change{Index: 123456, Part: "other", Delta: 65536},
		State:  private, Followups: 1,
	}
	r.Pattern = &requestshape.Pattern{Part: private, Hits: 3}
	r.Coach = []store.ContextAdvice{
		{Kind: private, Target: "results"},
		{Kind: "carry", Target: private},
		{Kind: "carry", Target: "messages"},
		{Kind: "carry", Target: "results", Carrier: -1},
		{Kind: "carry", Target: "results", Carrier: 1},
		{Kind: "recurring", Target: private},
		{Kind: "recurring", Target: "tools"},
		{Kind: "spike", Target: private},
		{Kind: "spike", Target: "total"},
	}
	if got := contextSummary(r).Advice; len(got) != 0 {
		t.Fatal(got)
	}
	r.Growth.Spike.State = requestshape.SpikeReverted
	checkContext(t, contextSummary(r), "advice", `[
		{"kind":"spike","target":"total","suggested_action":"check_one_off_input","hits":1,"delta_json_bytes":65536,"trend":"reverted","followups":1}
	]`)
	r.Legacy = r.Measured
	if got := contextSummary(r).Advice; len(got) != 0 {
		t.Fatal(got)
	}
}

func TestAdviceInterruptedFollowup(t *testing.T) {
	var r store.ContextReport
	r.Coach = []store.ContextAdvice{{Kind: "spike", Target: "messages"}}
	var q requestshape.Sequence
	for i, shape := range []*requestshape.Shape{insight.Measure([]byte("{}")), {Version: 1, Total: 20002, Messages: 20000, Other: 2}, nil} {
		r.Profile.Observe(private, shape)
		q.Observe(int64(i*10+1), 1, shape)
		r.Growth = q.Report()
		if i == 0 {
			continue
		}
		want := "observe_next_requests"
		if i == 2 {
			want = "check_measurement_gap"
		}
		if a := contextAdvice(r); len(a) != 1 || a[0].Action != want || a[0].Trend != "uncertain" {
			t.Fatal(i, a)
		}
	}
}

func TestAdvicePartialResult(t *testing.T) {
	// Including the JSON quotes, each output is exactly 16 KiB. Without
	// a call ID the fourth copy is measurable but cannot establish a repeat.
	value := strings.Repeat("x", (16<<10)-2)
	var events []insight.Event
	for i, id := range []string{"first", "second", "third", "unlinked"} {
		call := `"call_id":"` + private + `",`
		if id == "unlinked" {
			call = ""
		}
		body := []byte(`{"input":[{"type":"function_call_output",` + call + `"output":"` + value + `"}]}`)
		events = append(events, insight.Event{
			ID: private + id, Session: private, At: store.Today(now).From + int64(i)*10,
			DurationMS: 1, Known: true, Input: 100, Inbound: insight.Measure(body), Tools: insight.Tools(body),
		})
	}
	r := New(seed(t, events...), false)
	list, err := r.Sessions(now)
	if err != nil || len(list.Top) != 1 {
		t.Fatal(list, err)
	}
	full, err := r.Review(list.Top[0].Ref)
	if err != nil {
		t.Fatal(err)
	}
	checkPrivate(t, list)
	checkPrivate(t, full)
	const want = `[
		{"kind":"carry","target":"results","suggested_action":"limit_tool_output","hits":2,"repeated_result_bytes":32768,"partial":true},
		{"kind":"recurring","target":"results","suggested_action":"limit_tool_output","hits":4}
	]`
	checkContext(t, list.Top[0].Context, "advice", want)
	checkContext(t, full.Context, "advice", want)
}
