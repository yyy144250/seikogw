package benchbridge

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"time"

	exp "github.com/yyy144250/seikogw/internal/bench/experiment"
	"github.com/yyy144250/seikogw/internal/config"
	"github.com/yyy144250/seikogw/internal/server"
)

type Runner struct{}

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

func (Runner) Generate(ctx context.Context, in exp.Input) exp.Generation {
	patch := exp.Fixture(in.Trial.Task, "fixed")
	up, closeUp, err := listen(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/responses" {
			w.WriteHeader(400)
			return
		}
		respond(w, patch)
	}))
	if err != nil {
		return exp.Generation{Problem: "loopback_unavailable"}
	}
	defer closeUp()
	key := rand.Text()
	h := server.New(config.Config{UpstreamURL: up, GatewayKey: key})
	url, closeGateway, err := listen(h)
	if err != nil {
		return exp.Generation{Problem: "loopback_unavailable"}
	}
	defer closeGateway()
	if in.Config.Mode != "codex-loopback" {
		return exp.Generation{Problem: "unsupported_mode"}
	}
	return codex(ctx, in, url, key)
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
