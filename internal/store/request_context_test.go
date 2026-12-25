package store

import (
	"fmt"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/yyy144250/seikogw/internal/insight"
)

func TestRequestContext(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "requests"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	previous := sampleStream("conf", 10)
	previous.LauncherRevision = "older"
	before := sampleStream("before", 20)
	before.Session = "thread"
	before.Response = "start"
	base := sampleStream("base", 40)
	base.Parent = "start"
	base.Response = "next"
	base.Status = 502
	base.Failure = "HTTP 200 · 上游响应体为空"
	base.StreamEnd = insight.Uncertain
	after := sampleStream("after", 60)
	after.Parent = "next"
	other := sampleStream("other", 80)
	other.AccountRef = "another"
	other.Session = "unrelated"
	if err = db.write([]insight.Event{previous, before, base, after}); err != nil {
		t.Fatal(err)
	}
	a, err := db.RequestContext(&base, 4)
	if err != nil || !a.HasSession || a.Before == nil || a.Before.ID != "before" || a.After == nil || a.After.ID != "after" || a.FollowState != "completed" || a.Calls != 4 || a.Failures != 1 || a.Completed != 3 || a.VersionChanged {
		t.Fatalf("%+v %v", a, err)
	}
	if err = db.write([]insight.Event{other}); err != nil {
		t.Fatal(err)
	}
	pinned, err := db.RequestContext(&base, 4)
	if err != nil || !reflect.DeepEqual(pinned, a) {
		t.Fatal("snapshot changed", err)
	}
	b, err := db.RequestContext(&base, 5)
	if err != nil || b.FollowState != "changed" || b.Calls != 4 || b.After.ID != "after" {
		t.Fatal(b, err)
	}
	version, err := db.RequestContext(&before, 5)
	if err != nil || !version.VersionChanged {
		t.Fatal(version, err)
	}
}

func TestSharedSessionFollowUp(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "requests"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	a, b := sampleStream("failure", 10), sampleStream("later", 50)
	a.LauncherRevision, b.LauncherRevision = "", ""
	a.Session, b.Session = "thread", "thread"
	a.Status = 502
	b.Generation = "stop"
	if err = db.write([]insight.Event{a, b}); err != nil {
		t.Fatal(err)
	}
	f, err := db.FollowUp(a.ID)
	if err != nil || f.State != "unknown" || f.Later == nil || f.Later.ID != "later" || f.Later.Session == a.Session {
		t.Fatal(f, err)
	}
}

func TestRepeatedSymptoms(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "requests"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var batch []insight.Event
	for i := range 34 {
		e := sampleStream(fmt.Sprint(i), int64(700000+i*10))
		e.Client = "codex-login"
		e.LauncherRevision = ""
		e.AccountRef = ""
		e.Provider = -2
		e.Status = 502
		e.StreamEnd = insight.Uncertain
		e.Failure = "HTTP 200 · 上游响应体为空"
		switch i {
		case 0:
			e.At = 1
		case 1:
			e.CodexBuiltin = true
		case 2:
			e.Wire.Truncated = true
		case 3:
			e.Failure = "HTTP 200 · 上游返回网页，请检查网络代理或登录拦截"
		}
		batch = append(batch, e)
	}
	if err = db.write(batch); err != nil {
		t.Fatal(err)
	}
	d, err := db.Diagnose(Scope{Until: 900000})
	if err != nil || d.Total != 5 || len(d.Bursts) != 1 || d.Bursts[0].Count != 30 || d.Recurring != 0 || d.Verified != 0 {
		t.Fatalf("%+v %v", d, err)
	}
	g := d.Groups[0]
	if g.Count != 30 || !g.Similar || g.State != "unknown" || len(g.Samples) != 6 || g.Title == "" || g.Title == d.Groups[1].Title {
		t.Fatalf("%+v", g)
	}
}
