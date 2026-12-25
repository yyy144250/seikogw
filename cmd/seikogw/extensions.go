package main

import (
	"errors"
	"github.com/yyy144250/seikogw/internal/extensions"
	"sync"
)

// A directory may enter the registry only via the native picker.
// The main WebView cannot submit a path through this API.
type extensionHost struct {
	mu       sync.Mutex
	registry *extensions.Manager
	choose   func() (string, error)
	pending  *extensions.Info
	pages    map[string]string
}

var unavailableExtension = errors.New("扩展注册表不可用，请检查本机设置目录")

func (h *extensionHost) shutdown() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.registry != nil {
		h.registry.Close()
		h.registry = nil
	}
	h.pending = nil
}
func (d *Desktop) Extensions() ([]extensions.Info, error) {
	h := &d.ext
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.registry == nil {
		return nil, unavailableExtension
	}
	return h.registry.List(), nil
}
func (d *Desktop) PickExtension() (*extensions.Info, error) {
	h := &d.ext
	if h.choose == nil {
		return nil, unavailableExtension
	}
	dir, err := h.choose()
	h.mu.Lock()
	defer h.mu.Unlock()
	h.pending = nil
	if err != nil {
		return nil, errors.New("无法选择目录")
	}
	if dir == "" {
		return nil, nil
	}
	if h.registry == nil {
		return nil, unavailableExtension
	}
	info, err := h.registry.Preview(dir)
	if err != nil {
		return nil, err
	}
	h.pending = &info
	return &info, nil
}
func (d *Desktop) RegisterExtension(digest string) error {
	h := &d.ext
	h.mu.Lock()
	defer h.mu.Unlock()
	p := h.pending
	h.pending = nil
	if p == nil || p.Digest != digest || h.registry == nil {
		return errors.New("请重新选择扩展目录")
	}
	return h.registry.Register(p.Directory, digest)
}
func (d *Desktop) ChangeExtension(id, action string) error {
	h := &d.ext
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.registry == nil {
		return unavailableExtension
	}
	switch action {
	case "reload":
		return h.registry.Reload(id)
	case "disable":
		return h.registry.Disable(id)
	case "uninstall":
		return h.registry.Uninstall(id)
	}
	return errors.New("未知扩展操作")
}

func (d *Desktop) EnableExtension(id, digest string, grants []string) error {
	h := &d.ext
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.registry == nil {
		return unavailableExtension
	}
	return h.registry.Enable(id, digest, grants)
}
