package agentdata

import (
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
)

func TestFailureProgress(t *testing.T) {
	at := now.UnixMilli() - 10
	db := seed(t, insight.Event{ID: private, Session: private, Failure: private, FailureCode: private, Provider: 1, AccountRef: private, At: at, Status: 502, DurationMS: 2},
		insight.Event{ID: "other", At: at - 1, Provider: 1, AccountRef: private, Status: 503},
		insight.Event{ID: "cancel", At: at, Status: 499},
		insight.Event{ID: "old", At: at - time.Hour.Milliseconds()*24, Status: 503},
		insight.Event{ID: "overlap", Session: private, At: at + 2, Status: 200},
		insight.Event{ID: "aux", Session: private, At: at + 3, Status: 200, Purpose: "title"},
		insight.Event{ID: "ok", Session: private, At: at + 5, Status: 200, Purpose: "ordinary", Generation: insight.GenStop, StreamEnd: insight.Completed},
		insight.Event{ID: "future", Session: private, At: at + 99, Status: 200, Purpose: "ordinary"})
	r := New(db, false)
	list, err := r.Failures(t.Context(), now)
	if err != nil || list.Count != 2 || len(list.Rows) != 2 || list.Rows[0].Code != "unknown_502" || list.Rows[1].Line != 1 {
		t.Fatal(list, err)
	}
	checkPrivate(t, list)
	out, err := r.Progress(list.Rows[0].Ref)
	if err != nil || !out.SessionFound || out.Evidence.Ordinary != 1 || out.Evidence.Replies != 1 || out.Evidence.Auxiliary != 1 || out.Evidence.Overlap != 1 {
		t.Fatal(out, err)
	}
	checkPrivate(t, out)
	if other, err := r.Progress(list.Rows[1].Ref); err != nil || other.Evidence != nil || other.SessionFound {
		t.Fatal(other, err)
	}
	if _, err = r.Progress(private); err != ErrReference {
		t.Fatal(err)
	}
}
