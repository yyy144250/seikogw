package updates

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestCheck(t *testing.T) {
	h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != "SeikoGW-Update" || r.Header.Get("Authorization") != "" {
			t.Error("unexpected request headers")
		}
		switch r.URL.Path {
		case "/bad":
			fmt.Fprint(w, "invalid")
		case "/limited":
			w.WriteHeader(429)
		default:
			fmt.Fprint(w, `[
 {"tag_name":"v1.2.0-beta.10","prerelease":true,"assets":[{"name":"SeikoGW-v1.2.0-beta.10-macOS-arm64.zip","state":"uploaded"},{"name":"SeikoGW-v1.2.0-beta.10-macOS-arm64.dmg","state":"uploaded"}]},
 {"tag_name":"v1.2.0-beta.2","assets":[{"name":"SeikoGW-v1.2.0-beta.2-macOS-arm64.zip","state":"uploaded"}]},
 {"tag_name":"v1.3.0","draft":true,"assets":[{"name":"SeikoGW-v1.3.0-macOS-arm64.dmg","state":"uploaded"}]},
 {"tag_name":"v1.1.0","assets":[{"name":"SeikoGW-v1.1.0-macOS-arm64.zip","state":"uploaded"}]},
 {"tag_name":"v2.0.0","assets":[{"name":"SeikoGW-v2.0.0-macOS-arm64.dmg","state":"new"}]}
 ]`)
		}
	}))
	defer h.Close()
	for _, tc := range []struct {
		current, arch string
		want          Result
	}{
		{"v1.0.0", "arm64", Result{"v1.1.0", true, "zip"}},
		{"v1.2.0-beta.2", "arm64", Result{"v1.2.0-beta.10", true, "dmg"}},
		{"v1.2.0-beta.10", "arm64", Result{"v1.2.0-beta.10", false, "dmg"}},
		{"v1.4.0", "arm64", Result{"v1.1.0", false, "zip"}},
		{"dev", "arm64", Result{"v1.2.0-beta.10", false, "dmg"}},
		{"v1.0.0", "x86_64", Result{}},
	} {
		got, e := query(context.Background(), h.Client(), h.URL, tc.current, tc.arch)
		if e != nil || got != tc.want {
			t.Fatalf("%s: %#v %v", tc.current, got, e)
		}
	}
	for _, path := range []string{"/bad", "/limited"} {
		if _, e := query(context.Background(), h.Client(), h.URL+path, "v1.0.0", "arm64"); e == nil {
			t.Fatal(path)
		}
	}
}
func TestReleaseLinks(t *testing.T) {
	for _, tag := range []string{"v1.0.0/../../bad", "v1.2.0?bad", "v01.0.0", "dev"} {
		if _, err := Link(tag, "arm64", "dmg"); err == nil {
			t.Fatal(tag)
		}
	}
	if _, err := Link("v1.0.0", "arm64", "exe"); err == nil {
		t.Fatal("unknown format")
	}
	link, _ := Link("v1.0.0", "arm64", "dmg")
	if link != Page+"/download/v1.0.0/SeikoGW-v1.0.0-macOS-arm64.dmg" {
		t.Fatal(link)
	}
}
func TestPublicReleases(t *testing.T) {
	if os.Getenv("SEIKO_CHECK_GITHUB") != "1" {
		t.Skip("opt-in public endpoint")
	}
	got, err := Check("v0.1.0-beta.0", "arm64")
	if err != nil || !got.Available {
		t.Fatal(got, err)
	}
	t.Log(got)
}

type roundTrip func(*http.Request) (*http.Response, error)

func (fn roundTrip) RoundTrip(req *http.Request) (*http.Response, error) { return fn(req) }

func TestFeedFallback(t *testing.T) {
	const xml = `<feed><entry><link href="https://github.com/yyy144250/seikogw/releases/tag/v0.1.0-beta.1"/></entry><entry><link href="https://example.org/releases/tag/v9.9.9"/></entry></feed>`
	var heads int
	client := &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		status := 200
		if r.Method == "HEAD" {
			heads++
			if r.URL.Host != "github.com" {
				t.Fatal("unexpected host")
			}
			if strings.HasSuffix(r.URL.Path, ".dmg") {
				status = 404
			} else {
				status = 302
			}
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(xml))}, nil
	})}
	got, err := feed(context.Background(), client, Page+".atom", "v0.1.0-beta.0", "arm64")
	if err != nil || got != (Result{"v0.1.0-beta.1", true, "zip"}) || heads != 2 {
		t.Fatal(got, err)
	}
	got, err = feed(context.Background(), client, Page+".atom", "v0.0.1", "arm64")
	if err != nil || got != (Result{}) || heads != 2 {
		t.Fatal(got, err)
	}
}
