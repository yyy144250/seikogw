package plan

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestCatalogRenewal(t *testing.T) {
	old := client
	t.Cleanup(func() { client = old })
	for _, tc := range []struct {
		name                       string
		initial, renewal, after    int
		expired                    bool
		wantRequests, wantRenewals int
		reason                     string
	}{
		{"premature rejection", 401, 200, 200, false, 2, 1, ""},
		{"rejected twice", 401, 200, 401, false, 2, 1, "HTTP 401"},
		{"expired first", 401, 200, 401, true, 1, 1, "HTTP 401"},
		{"invalid grant", 401, 400, 0, false, 1, 1, "HTTP 401"},
		{"temporarily busy", 401, 503, 0, false, 1, 1, "授权服务繁忙"},
		{"forbidden", 403, 0, 0, false, 1, 0, "HTTP 403"},
		{"limited", 429, 0, 0, false, 1, 0, "HTTP 429"},
		{"service down", 503, 0, 0, false, 1, 0, "HTTP 503"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := Driver{&Store{Path: t.TempDir() + "/test"}, "test"}
			expiry := time.Now().Add(time.Hour)
			if tc.expired {
				expiry = time.Now()
			}
			if err := d.Store.save(state{Host: "test", Profiles: []registration{{Account: Account{ID: "test"}, Access: "old", Refresh: "before", Client: "c", Expiry: expiry, Scope: "chatgpt.tokens.use.direct"}}}); err != nil {
				t.Fatal(err)
			}
			requests, renewals := 0, 0
			client = &http.Client{Transport: fakeRefresh(func(r *http.Request) (*http.Response, error) {
				status, body := 0, "upstream-private-message"
				switch r.URL.String() {
				case issuer + "/api/accounts/oauth/token":
					renewals++
					if r.Method != "POST" || r.FormValue("refresh_token") != "before" {
						t.Fatal("unexpected renewal")
					}
					status = tc.renewal
					if status == 200 {
						body = `{"access_token":"new","refresh_token":"rotated","token_type":"Bearer","expires_in":3600}`
					}
				case resource + "/models":
					requests++
					if r.Method != "GET" {
						t.Fatal("unexpected method")
					}
					switch r.Header.Get("Authorization") {
					case "Bearer old":
						status = tc.initial
					case "Bearer new":
						status = tc.after
					default:
						t.Fatal("unexpected authorization")
					}
					if status == 200 {
						body = `{"models":[{"slug":"demo","visibility":"list"}]}`
					}
				default:
					t.Fatal("unexpected destination")
				}
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
			})}
			list, err := d.Models(t.Context())
			if requests != tc.wantRequests || renewals != tc.wantRenewals || strings.Contains(fmt.Sprint(err), "private") {
				t.Fatal(requests, renewals, err)
			}
			if tc.reason != "" {
				if err == nil || !strings.Contains(err.Error(), tc.reason) {
					t.Fatal(err)
				}
			} else if err != nil || len(list) != 1 || list[0].Slug != "demo" {
				t.Fatal(list, err)
			}
			if tc.renewal == 200 {
				// A delayed 401 for the previous access token must reuse the new one.
				if got, e := d.Store.accessAfter(t.Context(), d.ID, "old"); e != nil || got != "new" {
					t.Fatal("renewal not shared")
				}
			}
			if tc.wantRenewals > 0 {
				_, _ = d.Models(t.Context())
				if renewals != 1 {
					t.Fatal("renewal loop")
				}
			}
		})
	}
}
func TestCatalogSchema(t *testing.T) {
	for _, body := range []string{`null`, `{}`, `{"data":[]}`, `{"models":null}`, `{"models":[{}]}`, `{"models":[]} trailing`} {
		if _, e := models(strings.NewReader(body)); e == nil {
			t.Fatal("accepted invalid directory", body)
		}
	}
	for _, body := range []string{`{"models":[]}`, `{"models":[{"slug":"hidden","visibility":"hide"}]}`} {
		if m, e := models(strings.NewReader(body)); e != nil || len(m) != 0 {
			t.Fatal(m, e)
		}
	}
}
