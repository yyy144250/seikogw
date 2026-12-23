package catalog

import (
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func TestReference(t *testing.T) {
	r, e := ReadReference(strings.NewReader(`{"openai":{"models":{"m":{"id":"m","name":"Example","tool_call":true,"limit":{"context":9000,"output":500},"cost":{"input":1,"output":2,"cache_read":0.25}}}}}`))
	if e != nil {
		t.Fatal(e)
	}
	const url = "https://api.openai.com/v1/"
	v := r.Supplement(url, "m", Metadata{}, 42)
	if !v.ReferencePrice || v.Price.Cache != 0.25 || v.Window != 9000 || v.MaxOutput != 500 || len(v.Capabilities) != 1 {
		t.Fatal(v)
	}
	v = r.Supplement(url, "m", Decode([]byte(`{"context_window":1234,"supports_tools":false,"pricing":{"currency":"USD","input_per_million":3,"output_per_million":4}}`)), 42)
	if v.ReferencePrice || v.Price.Input != 3 || v.Window != 1234 || len(v.Capabilities) != 0 {
		t.Fatal(v)
	}
	if r.Supplement("https://proxy.example/v1", "m", Metadata{}, 42).Price != nil || r.Supplement(url, "m-v2", Metadata{}, 42).Price != nil {
		t.Fatal("wrong provider or version")
	}
	if _, e = ReadReference(strings.NewReader("{}")); e == nil {
		t.Fatal("empty reference")
	}
}

func TestLiveReference(t *testing.T) {
	if os.Getenv("SEIKO_ACCEPT_PUBLIC_CATALOG") != "1" {
		t.Skip("optional public catalog")
	}
	c := http.Client{Timeout: 25 * time.Second}
	res, e := c.Get("https://models.dev/api.json")
	if e != nil {
		t.Fatal(e)
	}
	defer res.Body.Close()
	r, e := ReadReference(res.Body)
	if e != nil {
		t.Fatal(e)
	}
	for _, name := range endpoints {
		t.Log(name, len(r[name]))
		if len(r[name]) == 0 {
			t.Error(name, "empty")
		}
	}
}
