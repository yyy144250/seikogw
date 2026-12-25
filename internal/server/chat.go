package server

// chat.go 处理三个模型入口的共同流程：鉴权、选路、重试、回传和记账。

import (
	"bytes"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"github.com/openai/openai-go/v4"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/protocol"
	"github.com/yyy144250/seikogw/internal/tokenref"
	"github.com/yyy144250/seikogw/internal/trace"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// handle 是三个模型接口的共同入口。先鉴权和校验，再扣额度、选上游，最后回传响应。
func (g *gateway) handle(w http.ResponseWriter, r *http.Request) {
	g.handleBound(w, r, nil)
}

func (g *gateway) handleBound(w http.ResponseWriter, r *http.Request, login *codexLogin) {
	rec := record{start: time.Now(), path: r.URL.Path}
	// defer 会在函数返回时执行。传指针让统计代码能看到最终状态，包括提前返回的错误。
	defer g.stats.add(&rec)
	session, _ := r.Context().Value(codexModelKey{}).(*codexSession)
	var event insight.Event
	if session != nil {
		defer func() {
			session.last.Store(&CodexResult{Native: login != nil, Builtin: login != nil && login.builtin, Outcome: event.Result(), Provider: event.Provider, Requested: event.Model, Upstream: event.Upstream, Status: rec.status, At: time.Now().UnixMilli()})
		}()
	}
	messages := r.URL.Path == messagesPath
	// 只向客户端返回网关定义的错误信息，避免原样暴露上游错误中的凭证。
	fail := func(code int, msg string) {
		rec.status = code
		kind := map[int]string{400: "invalid_request_error", 401: "authentication_error", 403: "permission_error", 404: "not_found_error", 413: "request_too_large", 429: "rate_limit_error", 529: "overloaded_error"}[code]
		if kind == "" {
			kind = "api_error"
		}
		body := protocol.Object{"error": protocol.Object{"type": kind, "message": msg}}
		if messages {
			body["type"] = "error"
		}
		writeJSON(w, code, body)
	}
	// 第一次只验身份，避免为未授权的请求读取大块数据。
	if code := g.gate.check(r, false); code != 0 {
		fail(code, "invalid gateway key")
		return
	}
	// 请求体只能读一次。最多缓存 16 MiB，每次重试都从这份数据重新读取。
	data, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 16<<20))
	var meta struct {
		ClientMetadata purposeMetadata `json:"client_metadata"`
		Previous       string          `json:"previous_response_id"`
		Model          string
		Stream         bool
	}
	if e != nil {
		fail(413, "cannot read request body")
		return
	}
	if json.Unmarshal(data, &meta) != nil || meta.Model == "" {
		fail(400, "expected JSON with model")
		return
	}
	// 鉴权和基础校验通过后才生成追踪记录，同一次请求的重试共用 ID。
	sessionID, conflict := insight.SessionEvidence(r.Header)
	if conflict {
		// Discard only the attribution hint; forward the original payload.
		meta.Previous = ""
	}
	event = insight.Event{Client: g.clientName, Session: sessionID, Parent: insight.Fingerprint(meta.Previous), ID: uuid.NewString(), At: rec.start.UnixMilli(), Model: meta.Model, Path: rec.path}
	if session != nil {
		event.Client = "codex-app"
	} else if entry, ok := r.Context().Value(launcherKey{}).(Launcher); ok {
		event.ConfiguredWindow = entry.ConfiguredWindow
		event.Client, event.LauncherRevision, event.ExpectedModel = entry.Client, entry.Revision, entry.Model
	}
	if login != nil {
		event.Purpose, event.PurposeSource = codexPurpose(login.signal, login.compact, meta.ClientMetadata)
	} else if session != nil || event.Client == "codex" {
		event.Purpose, event.PurposeSource = codexPurpose(r.Header, false, meta.ClientMetadata)
	}
	// 先保留原始请求模型用于诊断，再绑定桌面选择。别名映射仍由 adapt 完成。
	switch {
	case login != nil && codexSlug.MatchString(meta.Model):
		event.Client = "codex-login"
		event.CodexBuiltin = login.builtin
		if !loginAuthorized(login.headers) {
			fail(401, "Codex ChatGPT sign-in required")
			return
		}
	case login != nil:
		// Only explicitly selected, namespaced IDs can reach the unified pool.
		if login.builtin || session == nil || !session.allowed[meta.Model] || !strings.Contains(meta.Model, "/") {
			fail(403, "model not in Codex catalog")
			return
		}
		if login.compact {
			fail(400, "compact requires a native model")
			return
		}
		login = nil
	case session != nil && session.allowed != nil && !session.allowed[meta.Model]:
		fail(403, "model not in Codex catalog")
		return
	}
	if session != nil && session.model != "" && session.model != meta.Model {
		selected := session.model
		var body map[string]json.RawMessage
		if json.Unmarshal(data, &body) != nil || body == nil {
			fail(400, "invalid model request")
			return
		}
		body["model"], _ = json.Marshal(selected)
		data, _ = json.Marshal(body)
		meta.Model = selected
	}
	w.Header().Set("X-Seiko-Request-ID", event.ID)
	var finalBody []byte
	if g.sink != nil {
		event.StreamRequested = &meta.Stream
		event.Wire = &trace.Trace{OutputLimit: trace.OutputLimit(rec.path, data), Inbound: trace.Effort(rec.path, data)}
		rec.live = observe(r.Context(), &event)
		defer rec.live.finish()
		event.Tools = insight.Tools(data)
		event.Inbound = insight.Measure(data)
		defer func() {
			if rec.status >= 200 && rec.status < 300 && !event.RelayOnly {
				event.Audit = rec.auditResult(event.Upstream)
			}
			event.Requested = rec.requested
			event.Failure, event.FailureCode = rec.failure, rec.failureCode
			event.StreamEnd = rec.end
			event.Generation = rec.generation
			switch {
			case rec.status == 499 || r.Context().Err() != nil && rec.end == insight.MissingEnd:
				event.StreamEnd = insight.Canceled
			case rec.end == "" && meta.Stream:
				event.StreamEnd = insight.Uncertain
			case rec.end == "":
				event.StreamEnd = insight.NonStream
			}
			event.Status, event.Attempts = rec.status, rec.attempts
			event.Input, event.Output = rec.input, rec.output
			event.Response = insight.Fingerprint(rec.responseID)
			event.Known = rec.known
			event.CacheReported, event.CacheWrite = rec.cacheReported, rec.cacheWrite
			event.ReasoningReported = rec.reasoningReported
			event.Cached, event.Reasoning = rec.cached, rec.reasoning
			if t := rec.target; t != nil {
				event.Price = insight.Price{Input: t.InputPerMillion, Output: t.OutputPerMillion, Cache: t.CachePerMillion}
				event.Priced = event.Known && (event.Price.Input > 0 || event.Price.Output > 0 || event.Price.Cache > 0)
				if event.Priced {
					event.Cost = event.Price.Estimate(event.Input, event.Cached, event.Output)
				}
			}
			event.DurationMS, event.FirstMS = time.Since(rec.start).Seconds()*1000, rec.first.Seconds()*1000
			if a := event.Audit; a != nil && event.Known && finalBody != nil {
				a.TextTokens = tokenref.Count(finalBody)
				if n := a.TextTokens; n >= 1024 && event.Input-n >= 1024 && event.Input >= n+n/2+n%2 {
					a.TextGap = discrepancy("input_tokens", float64(event.Input), float64(n))
				}
			}
			if problem := event.Explain(); problem != nil {
				event.FailureCode = problem.Code
			} else {
				event.FailureCode = ""
			}
			g.sink.Record(event)
			if entry, ok := r.Context().Value(launcherKey{}).(Launcher); ok {
				entry.observe(&event)
			}
		}()
	}
	if tr, ok := g.sink.(*insight.Tracker); ok {
		if err := tr.Begin(&event); err != nil {
			fail(429, err.Error())
			return
		}
	}
	// 在重试循环外扣一次请求额度。即使所有上游都失败，也算一次已受理请求。
	if code := g.gate.check(r, true); code != 0 {
		fail(code, "quota or rate limit exceeded")
		return
	}
	// 只在本次请求内去重。下一次请求会重新选择，冷却状态由共享的 pool 保存。
	// 每次请求只取一次快照。所有重试和结果回写必须使用同一把池锁。
	routes := g.pool.Load()
	if login != nil {
		routes = login.pool() // No fallback from a native model to a configured API or account.
	}
	tried := map[*target]bool{}
	status := 503
	for {
		if r.Context().Err() != nil {
			rec.failure = ""
			rec.status = 499
			return
		}
		t := routes.pick(meta.Model, r.Header.Get("X-Seiko-Scene"), tried)
		if t == nil {
			// 一次都没试过且候选都在冷却，才返回 Retry-After。已经试过失败的线路不再重复提示冷却。
			if len(tried) == 0 {
				if sec, reason := routes.pause(meta.Model, r.Header.Get("X-Seiko-Scene")); sec > 0 {
					w.Header().Set("Retry-After", strconv.Itoa(sec))
					rec.failure = reason
					fail(status, reason)
					return
				}
			}
			if rec.failure != "" {
				fail(status, rec.failure)
				return
			}
			fail(status, "no available upstream")
			return
		}
		if event.Task.USD > 0 && (t.InputPerMillion <= 0 || t.OutputPerMillion <= 0) {
			routes.finish(t, 0, "")
			fail(429, "task budget requires configured prices")
			return
		}
		rec.failureCode, rec.failure = "", ""
		attemptStart := time.Now()
		tried[t] = true
		rec.attempts++
		if strings.HasPrefix(meta.Model, "group/") && len(event.Route) < 32 {
			event.Route = append(event.Route, insight.Attempt{Account: t.Source.Account, Model: t.UpstreamModel, Priority: t.Priority, Weight: t.Weight})
		}
		event.SourceKind, event.AccountRef = t.Source.Kind, t.Source.Account
		event.Provider, event.Upstream = t.ProviderID, t.UpstreamModel
		if event.Upstream == "" {
			event.Upstream = meta.Model
		}
		plan, err := adapt(t, rec.path, data, meta.Stream)
		if err != nil {
			routes.finish(t, 400, "")
			fail(400, err.Error())
			return
		}
		path := plan.path
		messages := plan.kind == messagesBridge
		reverse := plan.kind == chatFromResponses
		// Chat 转 Responses 时，上游必须走流式，否则无法等到完成事件再还原客户端格式。
		var req *http.Request
		var res *http.Response
		if t.Relay == nil {
			req, err = outbound(t, r, plan, meta.Stream || reverse)
			if err != nil {
				routes.finish(t, 400, "")
				fail(400, err.Error())
				return
			}
		}
		event.Protocol = path
		event.Adapted = event.Inbound
		if event.Inbound != nil && !bytes.Equal(data, plan.body) {
			event.Adapted = insight.Measure(plan.body)
		}
		event.OmittedTools = 0
		rec.waiting(&event)
		if t.Relay != nil {
			event.RelayOnly = true
			res, err = t.Relay.Forward(r.Context(), path, plan.body)
			if event.Wire != nil {
				a := trace.Attempt{Protocol: path, Effort: trace.Effort(path, plan.body), Relay: true}
				if res != nil {
					a.Status = res.StatusCode
				}
				event.Wire.Add(a)
			}
		} else {
			res, err = g.sendAttempt(t, plan, req, event.Wire, false)
		}
		// 只有明确拒绝原生协议，且尚未输出时，才在同一个目标上转换一次。
		// 订阅线路、只支持 Responses 的上游、Anthropic 官方地址，以及按金额计费的任务，都不做这次回退。
		if err == nil && t.Relay == nil && plan.kind == native && (path == responsesPath || path == messagesPath) && (res.StatusCode == 405 || res.StatusCode == 501) && !t.ResponsesOnly && t.Driver == nil && !strings.HasPrefix(req.URL.String(), "https://api.anthropic.com/") && event.Task.USD == 0 {
			fallback := target{Target: t.Target}
			fallback.ChatOnly = true
			next, convertErr := adapt(&fallback, rec.path, data, meta.Stream)
			if convertErr == nil {
				res.Body.Close()
				rec.attempts++
				messages = next.kind == messagesBridge
				plan = next
				retry, e := outbound(t, r, next, meta.Stream)
				if e != nil {
					routes.finish(t, 502, "")
					rec.failureCode = "endpoint"
					fail(502, "invalid Chat endpoint")
					return
				}
				event.Protocol = next.path
				if event.Inbound != nil {
					event.Adapted = insight.Measure(next.body)
				}
				rec.waiting(&event)
				res, err = g.sendAttempt(t, next, retry, event.Wire, true)
			}
		}
		if err != nil {
			status = 502
			rec.failureCode, rec.failure = transportFailure(err)
			if r.Context().Err() != nil {
				routes.finish(t, 0, "")
				rec.failure = ""
				rec.status = 499
				return
			}
			routes.finish(t, status, "")
			continue
		}
		if plan.kind == responsesBridge {
			var before, after struct{ Tools []json.RawMessage }
			if json.Unmarshal(data, &before) == nil && json.Unmarshal(plan.body, &after) == nil {
				event.OmittedTools = max(0, len(before.Tools)-len(after.Tools))
			}
		}
		status = res.StatusCode
		if login != nil {
			copyCodexHeaders(w.Header(), res.Header)
		}
		if n := len(event.Route); n > 0 && n == len(tried) {
			event.Route[n-1].Status = status
		}
		if observer, ok := t.Driver.(interface{ ObserveResponse(http.Header) }); ok {
			observer.ObserveResponse(res.Header)
		}
		// 这些状态尚未转发给客户端，可以关闭旧响应并尝试下一个候选。
		if status == 429 || status >= 500 {
			rec.failure = "上游返回 HTTP " + strconv.Itoa(status)
			routes.finish(t, status, res.Header.Get("Retry-After"))
			res.Body.Close()
			continue
		}
		defer res.Body.Close()
		if status < 200 || status >= 300 {
			routes.finish(t, status, "")
			if status < 400 {
				status = 502
			}
			rec.failure = "上游拒绝请求 HTTP " + strconv.Itoa(res.StatusCode)
			fail(status, "upstream rejected request")
			return
		}
		rec.live.update(func(c *LiveCall) { c.Stage = "receiving" })
		rec.target = t
		if t.Driver == nil && t.Relay == nil && len(plan.body) <= 128<<10 {
			finalBody = plan.body
		}
		rec.status = status
		// 从这里起响应属于当前上游，任何失败都不能再进入重试循环。
		contentType := res.Header.Get("Content-Type")
		sse := eventStreamType(contentType)
		var streamBody io.Reader = res.Body
		// Codex 登录的流式请求也可能收到被代理改写类型的 SSE。
		// 仅探测格式，不改变原生流的完成判定，compact 仍按 JSON 处理。
		expectEvents := t.RequireCompleted || reverse || (login != nil && !login.compact && meta.Stream)
		if expectEvents && !sse {
			streamBody, sse = rec.probeStream(res.Body, contentType, 60*time.Second)
		}
		if g.sink != nil {
			rec.protocol = event.Protocol
			if sse {
				rec.end = insight.MissingEnd
			}
		}
		if expectEvents && !sse {
			rec.failure = "HTTP " + strconv.Itoa(status) + " · " + rec.failure
			if r.Context().Err() != nil {
				rec.status, rec.failure = 499, ""
				routes.finish(t, 0, "")
				return
			}
			code := rec.failureStatus
			if code == 0 {
				code = 502
			}
			fail(code, rec.failure)
			routes.finish(t, code, res.Header.Get("Retry-After"))
			return
		} else if reverse {
			// 上游只接受 Responses，客户端却发的是 Chat 或 Messages，需要把事件流还原回去。
			err = fromResponses(w, streamBody, &rec, meta.Model, meta.Stream)
		} else if plan.kind == responsesBridge {
			if sse != meta.Stream {
				err = errors.New("unexpected stream mode")
				rec.failureCode = "conversion"
				fail(502, "unexpected Chat stream mode")
			} else if sse {
				err = bridgeStream(w, res.Body, &rec, meta.Model)
			} else if err = bridgeJSON(w, res.Body, &rec, meta.Model); err != nil {
				rec.failureCode = "conversion"
				fail(502, "invalid or incomplete Chat reply")
			}
		} else if sse {
			err = forwardStream(w, streamBody, messages, &rec)
			if t.RequireCompleted && !rec.completed {
				if rec.failure == "" {
					rec.failureCode, rec.failure = "stream_break", "事件流中断，未收到 response.completed"
				}
				err = errors.New("missing completion")
			}
		} else {
			err = forwardJSON(w, res.Body, messages, &rec)
			if err != nil {
				rec.failureCode = "invalid_body"
				fail(502, "invalid upstream response")
			}
		}
		if err != nil {
			if rec.failure == "" && (meta.Stream || sse) {
				if rec.failureCode == "" {
					rec.failureCode = "stream_processing"
				}
				rec.failure = "流式请求处理异常，请核对响应格式或连接状态"
			}
			rec.status = 502
			if expectEvents && rec.failureStatus != 0 {
				rec.status = rec.failureStatus
			}
			if r.Context().Err() != nil {
				rec.failure = ""
				rec.status = 499
				routes.finish(t, 0, "")
				return
			}
		}
		if rec.status >= 200 && rec.status < 300 {
			elapsed := rec.first - attemptStart.Sub(rec.start)
			if elapsed <= 0 {
				elapsed = time.Since(attemptStart)
			}
			routes.observeFirst(t, elapsed)
		}
		routes.finish(t, rec.status, "")
		return
	}
}

// forwardJSON 最多接收 32 MiB，多读一个字节以区分刚好达到上限和被截断。
// 原生接口只提取统计字段，回传时保留上游 JSON 的其他字段。
func forwardJSON(w http.ResponseWriter, body io.Reader, messages bool, rec *record) error {
	b, e := io.ReadAll(io.LimitReader(body, (32<<20)+1))
	var c openai.ChatCompletion
	if e != nil || len(b) > 32<<20 || !json.Valid(b) {
		return errors.New("invalid response")
	}
	e = json.Unmarshal(b, &c)
	if rec.path == responsesPath {
		rec.readResponsesJSON(b)
	} else {
		rec.readChat(c)
	}
	rec.observe(b)
	rec.meter(b)
	if messages {
		if e != nil {
			return e
		}
		reply, e := protocol.MessageFromChat(c)
		if e != nil {
			return e
		}
		encoded, err := protocol.MarshalMessage(reply)
		if err != nil {
			return err
		}
		writeJSON(w, 200, encoded)
	} else {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(rec.status)
		_, _ = w.Write(b)
	}
	return nil
}
