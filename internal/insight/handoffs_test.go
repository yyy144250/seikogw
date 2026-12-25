package insight

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestHandoffEvidence(t *testing.T) {
	p := Event{ID: "start", At: 10, DurationMS: 1, Requested: []Tool{{ID: "private-a"}, {ID: "private-b"}}}
	a := Event{ID: "first", At: 12, Tools: []Tool{{ID: "private-a", Result: "secret"}, {ID: "private-b", Result: "secret"}}}
	b := a
	b.ID = "carried"
	b.At = 13
	var h Handoffs
	for _, e := range []Event{b, a, p} {
		h.Observe(&e)
	}
	r := h.Report()
	data, _ := json.Marshal(r)
	if r.Matched != 2 || len(r.Samples) != 1 || r.Samples[0].Returned != "first" || strings.Contains(string(data), "private") || strings.Contains(string(data), "secret") {
		t.Fatal(string(data))
	}
	for _, e := range []Event{
		{ID: "again", At: 15, Requested: p.Requested},
		{ID: "same", At: 12, Tools: a.Tools},
		{ID: "overlap", At: 11, Tools: a.Tools},
		{ID: "old", At: 1, Tools: a.Tools},
		{ID: "different", At: 14, Tools: []Tool{{ID: "private-a", Result: "changed"}, {ID: "private-b"}}},
	} {
		var m Handoffs
		m.Observe(&p)
		m.Observe(&a)
		m.Observe(&e)
		if r := m.Report(); r.Ambiguous != 2 || len(r.Samples) != 0 {
			t.Fatal(e.ID, r)
		}
	}
}

func TestHandoffIncomplete(t *testing.T) {
	var h Handoffs
	h.Observe(&Event{ID: "a", Requested: []Tool{{ID: "one"}}, Tools: []Tool{{ID: "two", Result: "r"}}})
	h.Observe(&Event{ID: "b", Requested: make([]Tool, 128)})
	if r := h.Report(); !r.Partial || r.Pending != 1 || r.Unattributed != 1 || r.Matched != 0 {
		t.Fatal(r)
	}
	if got := Tools([]byte(`{"input":[{"type":"function_call_output","call_id":"a"},{"type":"function_call_output","call_id":"b","output":null}]}`)); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestInconsistentToolDeclarations(t *testing.T) {
	proposal := Requested(nil, []byte(`{"type":"response.output_item.done","item":{"call_id":"1","type":"function_call","name":"read"}}`))
	result := Tools([]byte(`{"input":[{"type":"function_call","call_id":"1","name":"write"},{"type":"function_call_output","call_id":"1","output":"denied"}]}`))
	var h Handoffs
	h.Observe(&Event{ID: "returned", Tools: result, At: 2})
	h.Observe(&Event{ID: "proposal", Requested: proposal, At: 1})
	if r := h.Report(); r.Matched != 0 || r.Ambiguous != 1 {
		t.Fatal(r)
	}
	conflicting := Requested(proposal, []byte(`{"type":"response.completed","response":{"output":[{"call_id":"1","type":"function_call","name":"write"}]}}`))
	if len(conflicting) != 1 || !conflicting[0].Conflict {
		t.Fatal(conflicting)
	}
}
