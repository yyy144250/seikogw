// Package extensionview runs reviewed development bundles in a separate
// nonpersistent WebView. No desktop bridge, URL handler or plugin path is shared.
package extensionview

import (
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"strings"
)

//go:embed bootstrap.js
var bootstrap string

type Page struct {
	Name, ID, Version, HostVersion, JS, CSS string
	Permissions                             []string
}

func document(p Page) string {
	nonce := rand.Text()
	raw, _ := json.Marshal(p)
	// JSON HTML escaping keeps the whole bundle inside the bootstrap string.
	return `<!doctype html><html lang="zh"><head><meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="default-src 'none'; base-uri 'none'; form-action 'none'; frame-src 'none'; connect-src 'none'; object-src 'none'; worker-src 'none'; img-src data:; style-src 'unsafe-inline'; script-src 'nonce-` + nonce + `'"><meta name="viewport" content="width=device-width,initial-scale=1"><style>
 :root{color-scheme:light dark;--seiko-bg:#fafbfc;--seiko-surface:white;--seiko-fg:#222730;--seiko-muted:#626a78;--seiko-border:#dee4ed;--seiko-accent:#285dcc}
 @media(prefers-color-scheme:dark){:root{--seiko-bg:#191b1f;--seiko-surface:#23262d;--seiko-fg:#eceef3;--seiko-muted:#b4bbca;--seiko-border:#383b43;--seiko-accent:#a2beff}}
 body{margin:0;font:14px system-ui;color:var(--seiko-fg);background:var(--seiko-bg)}
 </style></head><body><div id="root"></div><script nonce="` + nonce + `">` + strings.Replace(bootstrap, "__BUNDLE__", string(raw), 1) + `</script></body></html>`
}
