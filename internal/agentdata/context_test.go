package agentdata

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/requestshape"
	"github.com/yyy144250/seikogw/internal/store"
)

// Check the wire fields, including the absence of extra nested fields.
func checkContext(t *testing.T, report any, key, want string) {
	t.Helper()
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	var expected any
	if json.Unmarshal(data, &fields) != nil || json.Unmarshal([]byte(want), &expected) != nil || !reflect.DeepEqual(fields[key], expected) {
		t.Fatalf("unexpected %s: %v", key, fields[key])
	}
}

func TestContextWindows(t *testing.T) {
	day := store.Today(now).From
	tool := insight.Tool{ID: private + "-id", Name: private + "-tool", Result: private + "-digest", Action: private + "-args", Bytes: 8192}
	e := insight.Event{ID: private, At: day - 1, Session: private, Tools: []insight.Tool{tool}, Known: true, Input: 1000, Priced: true, Cost: 7,
		Inbound: &insight.Shape{Total: 80, Instructions: 10, Tools: 15, Messages: 20, Results: 30, Other: 5}}
	today := e
	today.ID, today.At = private+"-today", day
	today.Inbound = &insight.Shape{Version: 1, Total: 34, Instructions: 3, Messages: 6, Results: 20, Other: 5}
	last := today
	last.ID, last.At, last.Inbound = private+"-last", day+1, insight.Measure([]byte("{}"))
	missing := today
	missing.ID, missing.At, missing.Inbound = private+"-missing", day+2, nil
	invalid := today
	invalid.ID, invalid.At, invalid.Inbound = private+"-invalid", day+3, &insight.Shape{Total: 20, Tools: 30}
	db := seed(t, e, today, last, missing, invalid)
	for _, amounts := range []bool{false, true} {
		r := New(db, amounts)
		list, err := r.Sessions(now)
		if err != nil || len(list.Top) != 1 {
			t.Fatal(list, err)
		}
		row := list.Top[0]
		full, err := r.Review(row.Ref)
		if err != nil || (row.Today.USD != nil) != amounts || (full.Full.USD != nil) != amounts {
			t.Fatal(full, err)
		}
		if !amounts {
			checkPrivate(t, list)
			checkPrivate(t, full)
		}
		checkContext(t, row, "today_context", `{
			"requests":4,"measured":2,"invalid":1,"legacy":0,"total_json_bytes":36,
			"parts_json_bytes":{"instructions":3,"tools":0,"messages":6,"results":20,"other":7},
			"peak_request_json_bytes":34,"latest_measured_request_json_bytes":2,
			"advice":[{"kind":"carry","target":"results","suggested_action":"limit_tool_output","hits":3,"repeated_result_bytes":24576}]
		}`)
		checkContext(t, full, "session_context", `{
			"requests":5,"measured":3,"invalid":1,"legacy":1,"total_json_bytes":116,
			"parts_json_bytes":{"instructions":13,"tools":15,"messages":26,"results":50,"other":12},
			"peak_request_json_bytes":80,"latest_measured_request_json_bytes":2,
			"advice":[{"kind":"carry","target":"results","suggested_action":"limit_tool_output","hits":4,"repeated_result_bytes":32768}]
		}`)
	}
}

func TestContextMissingSizes(t *testing.T) {
	day := store.Today(now).From
	db := seed(t,
		insight.Event{ID: "missing", Session: private, At: day, Known: true, Input: 42},
		insight.Event{ID: "invalid", Session: private, At: day + 1, Inbound: &insight.Shape{Total: -5}},
	)
	r := New(db, false)
	list, err := r.Sessions(now)
	if err != nil || len(list.Top) != 1 {
		t.Fatal(list, err)
	}
	const coverage = `{"requests":2,"measured":0,"invalid":1,"legacy":0}`
	checkContext(t, list.Top[0], "today_context", coverage)
	full, err := r.Review(list.Top[0].Ref)
	if err != nil {
		t.Fatal(err)
	}
	checkContext(t, full, "session_context", coverage)
}

func TestContextAdjacentWindows(t *testing.T) {
	day := store.Today(now).From
	event := func(id string, offset int64, messages, results int) insight.Event {
		return insight.Event{ID: private + id, Session: private, At: day + offset, DurationMS: 1, Known: true, Input: 42,
			Inbound: &insight.Shape{Version: 1, Total: messages + results + 2, Messages: messages, Results: results, Other: 2}}
	}
	db := seed(t, event("yesterday", -10, 0, 0), event("first", 0, 80, 20),
		event("flat", 10, 80, 20), event("tie", 20, 90, 30), event("fall", 30, 100, 0))
	r := New(db, false)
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
	// Flat steps count as comparisons. The two growing parts tie today,
	// whereas the full session has a larger increase across midnight.
	checkContext(t, list.Top[0].Context, "adjacent_json_changes", `{
		"compared":3,"increases":1,"decreases":1,
		"largest_increase":{"bytes":20},
		"largest_decrease":{"bytes":-20,"part":"results","part_bytes":-30}
	}`)
	checkContext(t, full.Context, "adjacent_json_changes", `{
		"compared":4,"increases":2,"decreases":1,
		"largest_increase":{"bytes":100,"part":"messages","part_bytes":80},
		"largest_decrease":{"bytes":-20,"part":"results","part_bytes":-30}
	}`)
}

func TestContextAdjacentAllowlist(t *testing.T) {
	var report store.ContextReport
	report.Profile.Observe(private, insight.Measure([]byte("{}")))
	report.Profile.Observe(private, insight.Measure([]byte(`{"x":1}`)))
	report.Growth.Compared, report.Growth.Increases = 1, 1
	for _, part := range []string{private, "messages"} {
		delta := 5
		if part == "messages" {
			delta = -5
		}
		report.Growth.Rise = &requestshape.Change{Index: 2, Delta: 5, Part: part, PartDelta: delta}
		checkContext(t, contextSummary(report), "adjacent_json_changes", `{
			"compared":1,"increases":1,"decreases":0,"largest_increase":{"bytes":5}
		}`)
	}
}
