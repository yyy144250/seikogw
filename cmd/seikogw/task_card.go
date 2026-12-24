package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"path/filepath"
	"time"

	"github.com/google/uuid"
)

//go:embed task_card.html
var cardHTML string

type taskCard struct {
	server   *http.Server
	timer    *time.Timer
	expires  time.Time
	expected int
	applied  bool
}

func (r *taskRun) closeCard() {
	if r.card == nil {
		return
	}
	r.card.timer.Stop()
	r.card.server.Close()
	r.card = nil
}

func (d *Desktop) CloseTaskCard(id string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if r := d.runs[id]; r != nil {
		r.closeCard()
	}
}

// Only loopback is served. A phone must use an existing private port forward.
// A link can never select a different task, delta, or budget version.
func (d *Desktop) TaskCard(id string) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	r := d.runs[id]
	if r == nil || r.tracker.Current().Limit <= 0 {
		return "", errors.New("请选择有次数上限的任务")
	}
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return "", e
	}
	r.closeCard()
	token := uuid.NewString()
	c := &taskCard{expected: r.tracker.Current().Limit, expires: time.Now().Add(5 * time.Minute)}
	r.card = c
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(cardHTML))
	})
	mux.HandleFunc("/task", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if req.Header.Get("Authorization") != "Bearer "+token {
			w.WriteHeader(401)
			return
		}
		if req.Method != "GET" && req.Method != "POST" {
			w.WriteHeader(405)
			return
		}
		d.mu.Lock()
		if r.card != c || !time.Now().Before(c.expires) || req.Context().Err() != nil {
			d.mu.Unlock()
			w.WriteHeader(410)
			return
		}
		if req.Method == "POST" && !c.applied {
			if r.paused() || r.tracker.Extend(id, c.expected, 5) != nil {
				d.mu.Unlock()
				w.WriteHeader(409)
				return
			}
			c.applied = true
		}
		t := r.tracker.Current()
		u := r.stats()
		state := "可用"
		if r.paused() {
			state = "暂停"
		} else if t.Used >= t.Limit {
			state = "次数已用完"
		}
		result := struct {
			Client, State      string
			Tokens             int64
			Process            ProcessView
			Name               string
			Used, Limit        int
			Applied, Available bool
			Expires            int64
		}{r.launch.Name, state, u.Input + u.Output, processView(filepath.Dir(r.launch.path)), t.Name, t.Used, t.Limit, c.applied, !c.applied && !r.paused() && t.Limit == c.expected, c.expires.UnixMilli()}
		d.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	})
	c.server = &http.Server{Handler: mux, ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 10 * time.Second, MaxHeaderBytes: 8192}
	c.timer = time.AfterFunc(time.Until(c.expires), func() {
		d.mu.Lock()
		defer d.mu.Unlock()
		if r.card == c {
			r.closeCard()
		}
	})
	go c.server.Serve(l)
	return "http://" + l.Addr().String() + "/#" + token, nil
}
func (r *taskRun) paused() bool {
	t := r.tracker.Current()
	return r.launch.Paused || t.Uncertain || t.USD > 0 && t.Spent >= t.USD
}
