package main

import (
	"context"
	"errors"

	"github.com/yyy144250/seikogw/internal/extensionbridge"
	"github.com/yyy144250/seikogw/internal/extensions"
	"github.com/yyy144250/seikogw/internal/extensionview"
)

// One panel per extension. Neither the web UI nor the extension supplies a
// native handle, a path, or the identity used for authorizing messages.
func (d *Desktop) OpenExtension(id, page string) error {
	h := &d.ext
	h.mu.Lock()
	defer h.mu.Unlock()
	m := h.registry
	if m == nil {
		return unavailableExtension
	}
	inst, err := m.Start(id, page)
	if err != nil {
		return err
	}
	if h.pages == nil {
		h.pages = make(map[string]string)
	}
	if old := h.pages[id]; old != "" {
		m.Stop(old)
	}
	ctx := m.Context(inst.Token)
	in := make(chan string, 32)
	v := extensionview.Show(inst.Manifest.Name+" · SeikoGW", extensionview.Page{
		ID: id, Name: inst.Manifest.Name, Version: inst.Manifest.Version, HostVersion: extensions.HostVersion,
		JS: inst.JS, CSS: inst.CSS, Permissions: inst.Grants,
	}, func(raw string) {
		select {
		case in <- raw:
		default:
		}
	}, func() { m.Stop(inst.Token) })
	if v == 0 {
		m.Stop(inst.Token)
		return errors.New("本机不支持扩展页面，需要 macOS 桌面版")
	}
	h.pages[id] = inst.Token
	go func() {
		defer func() {
			v.Close()
			h.mu.Lock()
			defer h.mu.Unlock()
			if h.pages[id] == inst.Token {
				delete(h.pages, id)
			}
		}()
		servePage(ctx, m, inst.Token, in, v)
	}()
	return nil
}

func servePage(ctx context.Context, m *extensions.Manager, token string, in <-chan string, v extensionview.View) {
	bridge := extensionbridge.Session{
		Query:   extensionUsage,
		Allowed: func(p string) bool { return m.Allowed(token, p) },
		Reply:   v.Reply,
	}
	bridge.Serve(ctx, in)
}
