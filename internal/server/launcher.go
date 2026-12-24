package server

import (
	"context"
	"github.com/yyy144250/seikogw/internal/insight"
	"net/http"
	"sync/atomic"
)

type launcherKey struct{}

// Launcher describes one installed configuration, not a process or a credential.
type Launcher struct {
	ConfiguredWindow        int
	Client, Revision, Model string
	Latest                  *atomic.Pointer[LauncherResult]
}

// Last request to finish on this grant. The journal owns the full event.
type LauncherResult struct {
	ID, Model, Outcome string
	StreamEnd          insight.StreamEnd
	Generation         string `json:",omitempty"`
	At                 int64
}

func (l Launcher) observe(e *insight.Event) {
	if l.Latest != nil {
		l.Latest.Store(&LauncherResult{ID: e.ID, Model: e.Model, Outcome: e.Result(), StreamEnd: e.StreamEnd, Generation: e.Generation, At: e.At})
	}
}

// LauncherHandler gives each terminal entry an identity while keeping the
// same shared gateway, upstream pool, rate limiter, task tracker and metrics.
func LauncherHandler(next http.Handler, entry Launcher, key, gatewayKey string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if key == "" || gatewayKey == "" || r.Method != "POST" || (r.URL.Path != responsesPath && r.URL.Path != messagesPath && r.URL.Path != chatCompletionsPath) ||
			(auth != "" && auth != "Bearer "+key) || (auth == "" && r.Header.Get("X-Api-Key") != key) {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		r = r.Clone(context.WithValue(r.Context(), launcherKey{}, entry))
		r.Header.Del("X-Api-Key")
		r.Header.Set("Authorization", "Bearer "+gatewayKey)
		next.ServeHTTP(w, r)
	})
}
