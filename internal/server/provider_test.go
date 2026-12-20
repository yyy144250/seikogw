package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yyy144250/seikogw/internal/config"
)

// 同一服务商可以提供多个模型。客户端只知道网关 Key，上游只收到服务商 Key。
func TestNamedProvider(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer mock-provider-key" || r.Header.Get("X-Api-Key") != "" {
			t.Error("上游收到的凭证不符合预期")
		}
		if r.URL.Path != chatCompletionsPath {
			t.Errorf("上游路径错误 %s", r.URL.Path)
		}
		fmt.Fprint(w, `{"choices":[]}`)
	}))
	defer upstream.Close()
	t.Setenv("SEIKOGW_PROVIDER_DEMO", "mock-provider-key")
	t.Setenv("SEIKOGW_KEY", "client")
	t.Setenv("SEIKOGW_POLICY", fmt.Sprintf(`{
 "Providers":[{"Name":"personal","URL":"%s/v1","KeyEnv":"SEIKOGW_PROVIDER_DEMO"}],
 "Targets":[{"Provider":"personal","Model":"demo"},{"Provider":"personal","Model":"other"}]
 }`, upstream.URL))
	cfg, err := config.Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	h := New(cfg)
	if w := request(h); w.Code != 200 {
		t.Fatalf("调用失败 %d %s", w.Code, w.Body.String())
	}
}
