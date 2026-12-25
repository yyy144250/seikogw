package agentdata

import (
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/store"
	"testing"
)

func TestSessionReference(t *testing.T) {
	day := store.Today(now).From
	tool := insight.Tool{ID: private, Name: private, Action: private, Result: private}
	db := seed(t, insight.Event{ID: private, Session: private, At: day - 1, Known: true, Input: 100, Requested: []insight.Tool{tool}},
		insight.Event{ID: "second", At: day + 5, Session: private, Known: true, Input: 20, Tools: []insight.Tool{tool}},
		insight.Event{ID: "missing", At: day + 6, Session: "unknown"})
	r := New(db, false)
	list, err := r.Sessions(now)
	if err != nil || list.Count != 2 || len(list.Top) != 1 || *list.Top[0].Today.Input != 20 {
		t.Fatal(list, err)
	}
	checkPrivate(t, list)
	ref := list.Top[0].Ref
	out, err := r.Review(ref)
	if err != nil || *out.Full.Input != 120 || out.Tools.Matched != 1 || out.AsOf != list.AsOf {
		t.Fatal(out, err)
	}
	checkPrivate(t, out)
	if _, err := New(db, false).Review(ref); err != ErrReference {
		t.Fatal(err)
	}
	if _, err := r.Review(private); err != ErrReference {
		t.Fatal(err)
	}
	if _, err := r.Sessions(now); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Review(ref); err != ErrReference {
		t.Fatal(err)
	}
}
