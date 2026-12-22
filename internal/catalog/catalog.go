// Package catalog describes public model IDs independently of transport and credentials.
package catalog

import (
	"fmt"
	"github.com/yyy144250/seikogw/internal/config"
	"regexp"
	"strings"
)

type Source struct {
	Provider, Key int64
	Plan          string
	Label         string
}

func (s Source) Prefix() string {
	if s.Plan != "" {
		return "chatgpt/" + config.PlanSource(s.Plan).Account
	}
	return fmt.Sprintf("api/%d/%d", s.Provider, s.Key)
}

type Model struct {
	ID, Name, Upstream        string
	Source                    Source
	Kind                      string
	Context                   int
	Chat, Responses, Messages bool
}

var valid = regexp.MustCompile("^[a-zA-Z0-9_./:@+-]+$")

// A rename or a second account with the same model must never redirect an existing ID.
func Build(s Source, names []string) []Model {
	out := []Model{}
	if s.Plan == "" && (s.Provider <= 0 || s.Key <= 0) || s.Plan != "" && (s.Provider != 0 || s.Key != 0) {
		return out
	}
	seen := map[string]bool{}
	for _, n := range names {
		id := s.Prefix() + "/" + n
		if !valid.MatchString(n) || strings.HasPrefix(n, "-") || len(id) > 160 || seen[n] {
			continue
		}
		seen[n] = true
		m := Model{ID: id, Name: n, Upstream: n, Source: s, Chat: true, Responses: true, Messages: s.Plan == ""}
		// Entry protocols describe gateway support, not successful upstream probes.
		m.Kind = category(n)
		if m.Kind != "对话" && m.Kind != "编程" {
			m.Chat = false
			m.Responses = false
			m.Messages = false
		}
		if n == "hy4" || n == "hy4-flash" {
			m.Context = 1024000
		}
		out = append(out, m)
	}
	return out
}

var families = []struct {
	pattern *regexp.Regexp
	kind    string
}{
	{regexp.MustCompile("(?i)embed|rerank"), "向量"},
	{regexp.MustCompile("(?i)tts|whisper|audio|transcribe|realtime"), "音频"},
	{regexp.MustCompile("(?i)image|dall-e|sora"), "图像视频"},
	{regexp.MustCompile("(?i)moderation"), "审核"},
	{regexp.MustCompile("(?i)codex|coder|codebuddy"), "编程"},
}

func category(n string) string {
	for _, f := range families {
		if f.pattern.MatchString(n) {
			return f.kind
		}
	}
	return "对话"
}
