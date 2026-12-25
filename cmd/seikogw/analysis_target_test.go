package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	models "github.com/yyy144250/seikogw/internal/catalog"
	"github.com/yyy144250/seikogw/internal/localfile"
	"github.com/yyy144250/seikogw/internal/routegroup"
)

// 模拟已同步的目录。建立测试数据也不能发起目录请求。
func analysisFixture(t *testing.T, handler http.HandlerFunc) (*Desktop, string) {
	t.Helper()
	tempDB(t)
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	d := new(Desktop)
	for _, err := range []error{
		d.Add("provider-private", server.URL+"/tenant-private/v1/"),
		d.SaveLocalKey(1, 0, "first-private", "secret-one"),
		d.SaveLocalKey(1, 0, "second-private", "secret-two"),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	i, path, err := readIndex()
	if err != nil {
		t.Fatal(err)
	}
	i.Names["api/1/1"] = []string{"small", "hidden", "large-embedding"}
	i.Names["api/1/2"] = []string{"small"}
	i.Details["api/1/2"] = map[string]models.Metadata{"small": {MaxOutput: 512}}
	i.Prices["api/1/2/small"] = models.Price{Input: 10, Cache: 1, Output: 20}
	i.Hidden["api/1/1/hidden"] = true
	i.Groups = []routegroup.Group{{Name: "both", AllowPaid: true, IDs: []string{"api/1/1/small", "api/1/2/small"}}}
	if err = localfile.Write(path, i); err != nil {
		t.Fatal(err)
	}
	return d, server.URL
}

func TestAnalysisTargetsOffline(t *testing.T) {
	d, host := analysisFixture(t, func(http.ResponseWriter, *http.Request) { t.Error("unexpected network request") })
	targets, err := d.AnalysisTargets()
	if err != nil || len(targets) != 2 {
		t.Fatal(err, targets)
	}
	a, b := targets[0], targets[1]
	if a.Entry != "api/1/1/small" || a.Price != nil || a.MaxOutput != 4096 || b.Entry != "api/1/2/small" || b.Host != host || b.Account != "second-private #2" || b.Provider != "provider-private" || b.Model != "small" || b.Price == nil || b.Price.Output != 20 || b.Quote != "本地设置" || b.MaxOutput != 512 {
		t.Fatal(targets)
	}
	if !slices.Equal(a.OutputLimits, []int{1024, 2048, 4096, 8192, 16384}) || !slices.Equal(b.OutputLimits, []int{512}) {
		t.Fatal(targets)
	}
	raw, err := json.Marshal(targets)
	if err != nil || strings.Contains(string(raw), "secret-") || strings.Contains(string(raw), "tenant-private") {
		t.Fatal("private data in targets")
	}
	if err = d.Toggle(1, 2, false); err != nil {
		t.Fatal(err)
	}
	if targets, err = d.AnalysisTargets(); err != nil || len(targets) != 1 || targets[0].Entry != a.Entry {
		t.Fatal(err, targets)
	}
	if err = d.Toggle(1, 0, false); err != nil {
		t.Fatal(err)
	}
	if targets, err = d.AnalysisTargets(); err != nil || len(targets) != 0 {
		t.Fatal(err, targets)
	}
}

func TestAnalysisEndpoint(t *testing.T) {
	for _, base := range []string{"http://example.org", "https://user@example.org", "https://example.org?a=b", "https://example.org/#test", "http://127.0.0.1:8080", "https://copilot.tencent.com/v2"} {
		if host, _ := analysisEndpoint(base, "127.0.0.1:8080"); host != "" {
			t.Error(base)
		}
	}
	if host, endpoint := analysisEndpoint("https://example.org/private/v1/", ""); host != "https://example.org" || endpoint != "https://example.org/private/v1/chat/completions" {
		t.Fatal(host, endpoint)
	}
}
