package main

import (
	"strings"

	"github.com/yyy144250/seikogw/internal/brief"
)

// ExtensionTicket is a host-only action on the request the user selected.
// Neither raw events nor the preview's local links are sent to extension code.
func (d *Desktop) ExtensionTicket(id, action, requestID string) (string, error) {
	h := &d.ext
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.registry == nil {
		return "", unavailableExtension
	}
	template, err := h.registry.Action(id, action)
	if err != nil {
		return "", err
	}
	preview, err := d.AnalysisPreview(brief.Source{Kind: "request", ID: requestID}, brief.Options{})
	if err != nil {
		return "", err
	}
	return strings.Replace(template, "{{evidence}}", preview.Text, 1), nil
}
