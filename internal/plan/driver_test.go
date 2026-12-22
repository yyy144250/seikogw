package plan

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"
)

func TestDriver(t *testing.T) {
	ms, e := models(strings.NewReader(`{"models":[{"slug":"a","visibility":"hide"},{"slug":"b","visibility":"list","display_name":"Demo"}]}`))
	if e != nil || len(ms) != 1 || ms[0].Name != "Demo" {
		t.Fatal(ms, e)
	}
	d := Driver{&Store{Path: t.TempDir() + "/p"}, "demo"}
	if e = d.Store.save(state{Host: "host", Profiles: []registration{{Account: Account{ID: "demo"}, Access: "test", Scope: "chatgpt.tokens.use.direct", Expiry: time.Now().Add(time.Hour)}}}); e != nil {
		t.Fatal(e)
	}
	payload := []byte(`{"model":"b","input":"hello","store":true,"metadata":{}}`)
	ctx := context.Background()
	req, e := d.Build(ctx, "/v1/responses", payload, true)
	if e != nil {
		t.Fatal(e)
	}
	b, _ := io.ReadAll(req.Body)
	if req.URL.String() != resource+"/responses" || req.Header.Get("Authorization") != "Bearer test" || !strings.Contains(string(b), `"store":false`) || strings.Contains(string(b), "metadata") {
		t.Fatal("invalid plan request")
	}
	if _, e = d.Build(ctx, "/v1/chat/completions", payload, true); e == nil {
		t.Fatal("unsupported protocol")
	}
	if _, e = d.Build(ctx, "/v1/responses", payload, false); e == nil {
		t.Fatal("unsupported mode")
	}
}
