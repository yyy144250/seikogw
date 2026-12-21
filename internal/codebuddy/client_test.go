package codebuddy

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

type fake func(*http.Request) (*http.Response, error)

func (f fake) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestSeparateKeys(t *testing.T) {
	old := client.Transport
	defer func() { client.Transport = old }()
	client.Transport = fake(func(r *http.Request) (*http.Response, error) {
		body := `{"code":0,"data":{"quota":"-"}}`
		if r.URL.String() == Catalog {
			if r.Header.Get("X-Api-Key") != "ck_test" || r.Header.Get("Authorization") != "Bearer ck_test" {
				t.Error("目录鉴权")
			}
			body = `{"code":0,"data":{"agents":[{"name":"cli","models":["echo","demo","demo"]}]}}`
		} else {
			if !strings.HasPrefix(r.URL.String(), Usage+"/") || r.Header.Get("Authorization") != "Bearer tai_test" || r.Header.Get("X-Api-Key") != "" {
				t.Error("凭证混用")
			}
			if strings.HasSuffix(r.URL.Path, "usage/total") {
				body = `{"code":0,"data":{"cost":"15.80"}}`
			}
			if strings.HasSuffix(r.URL.Path, "daily") {
				body = "bad"
			}
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	ids, e := Models(t.Context(), "ck_test")
	if e != nil || len(ids) != 1 || ids[0] != "demo" {
		t.Fatal(ids, e)
	}
	q, e := Balance(t.Context(), "tai_test")
	if e != nil || q.Total != nil || q.Used == nil || *q.Used != 15.8 {
		t.Fatal(q, e)
	}
}
