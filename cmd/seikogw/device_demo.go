package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/yyy144250/seikogw/internal/peer"
)

// This reserved ID never resolves against a user's API catalog.
const demoModel = "test/0/0/seiko-check"

func (d *Desktop) DemoInvitation() (string, error) {
	h := &d.devices
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.host == nil {
		return "", errors.New("请先开启共享")
	}
	return h.host.Invite(peer.Scope{Models: []string{demoModel}})
}

func serveDemo(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/model/status" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	var req struct {
		Model, Input string
		Stream       bool
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req) != nil || req.Model != demoModel || !req.Stream || req.Input != "seiko-check" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	io.WriteString(w, "event: response.output_text.delta\ndata: "+`{"type":"response.output_text.delta","delta":"seiko-check-ok"}`+"\n\n")
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
	io.WriteString(w, "event: response.completed\ndata: "+`{"type":"response.completed","response":{"id":"resp_demo","status":"completed"}}`+"\n\n")
}

// Exercise the real task endpoint, admission counter and paired stream. No
// caller-controlled payload, host, or fallback model is accepted.
func (d *Desktop) SendDemo(id string) error {
	d.mu.Lock()
	r := d.runs[id]
	if r == nil || r.launch.Model == "" || d.srv == nil {
		d.mu.Unlock()
		return errors.New("任务已失效")
	}
	model, token, address := r.launch.Model, r.launch.token, d.address
	d.mu.Unlock()
	link := d.remoteLink(model)
	if link == nil || link.Grant.Scope.Models[0] != demoModel {
		return errors.New("仅支持模拟邀请创建的任务")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	body, _ := json.Marshal(map[string]any{"model": model, "input": "seiko-check", "stream": true})
	req, e := http.NewRequestWithContext(ctx, "POST", "http://"+address+"/v1/responses", bytes.NewReader(body))
	if e != nil {
		return e
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	client := http.Client{Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, e := client.Do(req)
	if e != nil {
		return errors.New("无法连接本机任务网关")
	}
	defer res.Body.Close()
	data, e := io.ReadAll(io.LimitReader(res.Body, 8192))
	if res.StatusCode == 429 {
		return errors.New("任务请求次数已用完")
	}
	if e != nil || res.StatusCode != 200 || !bytes.Contains(data, []byte("seiko-check-ok")) || !bytes.Contains(data, []byte("response.completed")) {
		return errors.New("模拟响应未完成，请检查共享设备和授权")
	}
	return nil
}
