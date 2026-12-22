package plan

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type fakeRefresh func(*http.Request) (*http.Response, error)

func (f fakeRefresh) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestRefreshBurst(t *testing.T) {
	old := client
	defer func() { client = old }()
	for _, status := range []int{200, 503} {
		var count atomic.Int32
		client = &http.Client{Transport: fakeRefresh(func(r *http.Request) (*http.Response, error) {
			count.Add(1)
			if r.FormValue("refresh_token") != "before" {
				t.Error("wrong registration")
			}
			return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(`{"access_token":"new","refresh_token":"rotated","token_type":"Bearer","expires_in":3600}`))}, nil
		})}
		s := Store{Path: t.TempDir() + "/p"}
		if e := s.save(state{Host: "h", Profiles: []registration{{Account: Account{ID: "a"}, Client: "c", Scope: "chatgpt.tokens.use.direct", Access: "old", Expiry: time.Now(), Refresh: "before"}}}); e != nil {
			t.Fatal(e)
		}
		var wg sync.WaitGroup
		for range 8 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				v, e := s.access(context.Background(), "a")
				if status == 200 && (v != "new" || e != nil) || status == 503 && e == nil {
					t.Error("wrong refresh result")
				}
			}()
		}
		wg.Wait()
		v, e := s.load()
		if e != nil || count.Load() != 1 || status == 200 && v.find("a").Refresh != "rotated" || status == 503 && v.find("a").Refresh != "before" {
			t.Fatal("refresh burst or incorrect rotation", e)
		}
	}
}
