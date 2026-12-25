package insight

// session.go 从请求头提取会话标识摘要，并按 previous_response_id 串联同一会话。

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"strings"
)

// 只保留会话标识摘要，不通过时间相近猜测两个独立任务属于同一人。
func Fingerprint(value string) string {
	if value == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(value))
	return fmt.Sprintf("%x", sum[:12])
}

// Session 从已知会话请求头中提取摘要。没有可靠来源时返回空字符串。
func Session(h http.Header) string {
	id, _ := SessionEvidence(h)
	return id
}

// SessionEvidence accepts repeated, identical values. A conflicting request
// cannot safely inherit a session via previous_response_id either.
func SessionEvidence(h http.Header) (digest string, conflict bool) {
	var value string
	for _, k := range []string{"X-Seiko-Session", "Session-Id", "Session_id", "X-Claude-Code-Session-Id"} {
		for _, raw := range h.Values(k) {
			id := strings.TrimSpace(raw)
			if id == "" {
				continue
			}
			if strings.Contains(id, ",") || value != "" && id != value {
				return "", true
			}
			value = id
		}
	}
	return Fingerprint(value), false
}

// SessionScope prevents one client, device or dedicated entry from
// inheriting another entry's session via a reused ID.
func SessionScope(e *Event) string {
	scope := fmt.Sprintf("%q|%q|%t|%q|%q", e.OriginDevice, e.Client, e.CodexBuiltin, e.Task.ID, e.LauncherRevision)
	if e.RelayOnly {
		scope += "|relay"
	}
	if e.Path == "local" {
		scope += "|local"
	}
	return Fingerprint(scope)
}

// SessionKey converts one journal fingerprint into the public, scoped
// identifier. Apply only at the read boundary, never to an existing key.
func SessionKey(e *Event) string {
	if e.Session == "" {
		return ""
	}
	_, key := SessionIdentity(e)
	return key
}

// SessionIdentity also supplies the scope needed to resolve missing headers.
func SessionIdentity(e *Event) (scope, key string) {
	scope = SessionScope(e)
	if e.Session != "" {
		key = Fingerprint(scope + "|" + e.Session)
	}
	return scope, key
}

// Link is the bounded, in-page compatibility projection. Resolve only
// unique parents leading to an explicit session, regardless of row order.
func Link(rows []Event) {
	type key struct{ scope, response string }
	parents := map[key]int{}
	children := map[key][]int{}
	var queue []int
	for i := range rows {
		r := &rows[i]
		if r.Session != "" {
			queue = append(queue, i)
		}
		if r.Response == "" && r.Parent == "" {
			continue
		}
		scope := SessionScope(r)
		if r.Response != "" {
			k := key{scope, r.Response}
			if _, ok := parents[k]; ok {
				parents[k] = -1
			} else {
				parents[k] = i
			}
		}
		if r.Parent != "" && r.Session == "" {
			k := key{scope, r.Parent}
			children[k] = append(children[k], i)
		}
	}
	for len(queue) > 0 {
		i := queue[0]
		queue = queue[1:]
		r := &rows[i]
		if r.Response == "" {
			continue
		}
		k := key{SessionScope(r), r.Response}
		if parents[k] != i {
			continue
		}
		for _, j := range children[k] {
			rows[j].Session = r.Session
			queue = append(queue, j)
		}
	}
}
