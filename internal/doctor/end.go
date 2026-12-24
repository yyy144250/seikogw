package doctor

import (
	"github.com/yyy144250/seikogw/internal/insight"
	"net/http"
	"net/http/httptest"
)

type streamPeer string

func (s streamPeer) RoundTrip(r *http.Request) (*http.Response, error) {
	r.Body.Close()
	w := httptest.NewRecorder()
	w.Header().Set("Content-Type", "text/event-stream")
	w.WriteString(string(s))
	return w.Result(), nil
}

type observation struct{ e insight.Event }

func (o *observation) Record(e insight.Event) { o.e = e }

// StreamChecks verifies both bytes delivered and evidence recorded by the gateway.
func StreamChecks(factory func(http.RoundTripper, insight.Sink) http.Handler) []Check {
	var checks []Check
	for _, tc := range []struct {
		end, name string
		want      insight.StreamEnd
		outcome   string
	}{
		{"response.completed", "正常完成", insight.Completed, "success"},
		{"", "缺少结束事件", insight.MissingEnd, "unknown"},
		{"response.failed", "明确失败", insight.StreamFailed, "failure"},
		{"response.incomplete", "明确未完成", insight.Incomplete, "failure"},
	} {
		body := "data: {\"type\":\"response.output_text.delta\",\"delta\":\"demo\"}\n\n"
		if tc.end != "" {
			body += "data: {\"type\":\"" + tc.end + "\"}\n\n"
		}
		o := new(observation)
		w := request(factory(streamPeer(body), o), `{"model":"demo","stream":true,"input":"ping"}`)
		check := Check{ID: "native-" + string(tc.want), Name: "原生 Responses · " + tc.name}
		check.Passed = w.Code == 200 && w.Body.String() == body && o.e.Status == 200 && o.e.StreamEnd == tc.want && o.e.Result() == tc.outcome
		if !check.Passed {
			check.Hint = "核对原生事件流透传和终止记录"
		}
		checks = append(checks, check)
	}
	return checks
}
