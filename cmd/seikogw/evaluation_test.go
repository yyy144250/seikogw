package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestQualityProbe(t *testing.T) {
	var calls atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var b struct {
			Model    string
			Max      int `json:"max_tokens"`
			Messages []struct{ Content string }
			Tools    []any
		}
		if json.NewDecoder(r.Body).Decode(&b) != nil || b.Max != 128 || len(b.Messages) != 1 || r.URL.Path != "/v1/chat/completions" {
			t.Error("invalid request")
			return
		}
		msg := map[string]any{"content": `{"total":30,"ids":["B","D"]}`}
		if len(b.Tools) > 0 {
			msg = map[string]any{"tool_calls": []any{map[string]any{"type": "function", "function": map[string]any{"name": "reserve", "arguments": `{"count":3,"sku":"A17"}`}}}}
		}
		if b.Model == "bad" {
			msg = map[string]any{"content": "private"}
		}
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": msg}}})
	}))
	defer s.Close()
	for _, k := range []string{"工具参数", "结构化提取"} {
		if err := probe(t.Context(), s.URL, "", "m", k); err != nil {
			t.Fatal(err)
		}
	}
	for _, k := range []string{"工具参数", "结构化提取", "上下文检索"} {
		if err := probe(t.Context(), s.URL, "", "bad", k); err == nil || strings.Contains(err.Error(), "private") {
			t.Fatal(err)
		}
	}
	if calls.Load() != 5 {
		t.Fatal(calls.Load())
	}
}

func TestProbeEntry(t *testing.T) {
	var hits atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.Header.Get("Authorization") != "Bearer fake" {
			t.Error("wrong account")
		}
		w.Write([]byte(`{"choices":[{"message":{"content":"{\"ids\":[\"B\",\"D\"],\"total\":30}"}}]}`))
	}))
	defer s.Close()
	d, _, id := buddyFixture(t, s.URL)
	if _, e := d.ProbeEntry(id, "结构化提取"); e != nil {
		t.Fatal(e)
	}
	if e := d.SetVisible(id, false); e != nil {
		t.Fatal(e)
	}
	for _, entry := range []string{id, "api/1/2/demo", "chatgpt/test/demo"} {
		if _, e := d.ProbeEntry(entry, "工具参数"); e == nil {
			t.Fatal(entry)
		}
	}
	if hits.Load() != 1 {
		t.Fatal(hits.Load())
	}
}
