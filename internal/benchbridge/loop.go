package benchbridge

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"github.com/yyy144250/seikogw/internal/insight"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	exp "github.com/yyy144250/seikogw/internal/bench/experiment"
	"github.com/yyy144250/seikogw/internal/config"
	"github.com/yyy144250/seikogw/internal/server"
)

type Runner struct {
	nativeStatus, requests int
	omitUsage              bool
}

// Neither the gateway nor its destination is supplied by the experiment file.
func listen(h http.Handler) (string, func(), error) {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 5 * time.Second}
	go srv.Serve(l)
	return "http://" + l.Addr().String(), func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if srv.Shutdown(ctx) != nil {
			srv.Close()
		}
	}, nil
}

func (b Runner) Generate(ctx context.Context, in exp.Input) (g exp.Generation) {
	patch := exp.Fixture(in.Trial.Task, exp.Sample(in.Config, in.Trial))
	o := &observer{evidence: exp.Evidence{TrialID: in.Trial.ID}}
	tracker, err := insight.NewRun(o, in.Trial.ID, in.Config.RequestLimit, 0)
	if err != nil || in.Config.RequestLimit < 1 {
		return exp.Generation{Problem: "invalid_limit"}
	}
	defer func() { g.Trace = o.finish(tracker.Current().Used) }()
	up, closeUp, err := listen(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		o.receive(r)
		chat := r.URL.Path == "/v1/chat/completions"
		if !chat && b.nativeStatus != 0 {
			w.WriteHeader(b.nativeStatus)
			return
		}
		if in.Config.Mode == "codex-loopback" {
			respond(w, patch)
			return
		}
		msg, _ := json.Marshal(map[string]string{"patch": string(patch)})
		w.Header().Set("Content-Type", "application/json")
		usage := `,"usage":{"input_tokens":7,"output_tokens":3}`
		if chat {
			usage = `,"usage":{"prompt_tokens":7,"completion_tokens":3}`
		}
		if b.omitUsage {
			usage = ""
		}
		if chat {
			fmt.Fprintf(w, `{"choices":[{"message":{"role":"assistant","content":%q},"finish_reason":"stop"}]%s}`, msg, usage)
		} else {
			fmt.Fprintf(w, `{"object":"response","status":"completed","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":%q}]}]%s}`, msg, usage)
		}
	}))
	if err != nil {
		return exp.Generation{Problem: "loopback_unavailable"}
	}
	defer closeUp()
	key := rand.Text()
	h, _, _ := server.NewTracked(config.Config{UpstreamURL: up, GatewayKey: key}, tracker)
	url, closeGateway, err := listen(h)
	if err != nil {
		return exp.Generation{Problem: "loopback_unavailable"}
	}
	defer closeGateway()
	switch in.Config.Mode {
	case "codex-loopback":
		return codex(ctx, in, url, key)
	case "loopback", "synthetic":
		for range max(1, b.requests) {
			g = simulate(ctx, in, url, key)
			if g.Problem != "" {
				break
			}
		}
		return g
	default:
		return exp.Generation{Problem: "unsupported_mode"}
	}
}

func simulate(ctx context.Context, in exp.Input, url, key string) exp.Generation {
	body := fmt.Sprintf(`{"model":%q,"input":"fixture","reasoning":{"effort":%q}}`, in.Config.Model, in.Trial.Effort)
	r, err := http.NewRequestWithContext(ctx, "POST", url+"/v1/responses", strings.NewReader(body))
	if err != nil {
		return exp.Generation{Problem: "request_invalid"}
	}
	r.Header.Set("Authorization", "Bearer "+key)
	r.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(r)
	if err != nil {
		return exp.Generation{Problem: "transport_error"}
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return exp.Generation{Problem: fmt.Sprintf("gateway_%d", resp.StatusCode)}
	}
	var m struct {
		Output []struct{ Content []struct{ Text string } }
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 6*exp.MaxPatch)).Decode(&m) != nil || len(m.Output) != 1 || len(m.Output[0].Content) != 1 {
		return exp.Generation{Problem: "invalid_response"}
	}
	return capture(strings.NewReader(m.Output[0].Content[0].Text))
}
func respond(w http.ResponseWriter, patch []byte) {
	msg, _ := json.Marshal(map[string]string{"patch": string(patch)})
	str, _ := json.Marshal(string(msg))
	w.Header().Set("Content-Type", "text/event-stream")
	for _, event := range []string{
		`{"type":"response.created","response":{"id":"resp_demo","status":"in_progress","output":[]}}`,
		`{"type":"response.output_item.added","output_index":0,"item":{"type":"message","id":"msg_demo","role":"assistant","content":[]}}`,
		fmt.Sprintf(`{"type":"response.output_text.delta","output_index":0,"item_id":"msg_demo","delta":%s}`, str),
		fmt.Sprintf(`{"type":"response.output_item.done","output_index":0,"item":{"type":"message","id":"msg_demo","role":"assistant","content":[{"type":"output_text","text":%s}]}}`, str),
		`{"type":"response.completed","response":{"id":"resp_demo","status":"completed","usage":{"input_tokens":7,"output_tokens":3,"total_tokens":10}}}`,
	} {
		fmt.Fprintf(w, "data: %s\n\n", event)
		w.(http.Flusher).Flush()
	}
}
