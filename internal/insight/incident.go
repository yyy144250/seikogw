package insight

// Incident returns one primary symptom per request, without inferring causes.
func (e *Event) Incident() string {
	if e.Result() == "canceled" {
		return "客户端取消"
	}
	code := e.Status
	if w := e.Wire; w != nil && !w.Truncated && len(w.Attempts) > 0 && len(w.Attempts) == e.Attempts {
		if last := w.Attempts[len(w.Attempts)-1].Status; last >= 400 {
			code = last
		}
	}
	switch {
	case code == 401 || code == 403:
		return "授权失败"
	case code == 429 && e.Attempts == 0:
		return "本机预算或请求限制"
	case code == 429:
		return "上游限流或额度"
	case code == 405 || code == 501:
		return "协议不兼容"
	case code == 503 && e.Attempts == 0:
		return "无可用线路"
	case code >= 500 && e.Attempts > 0 && e.Wire != nil && !e.Wire.Truncated && len(e.Wire.Attempts) == e.Attempts && e.Wire.Attempts[e.Attempts-1].Status >= 500:
		return "上游服务异常"
	case e.Generation == GenTruncated:
		return "输出被截断"
	case e.Generation == GenContextLimit:
		return "上下文超限"
	case e.Generation == GenFiltered || e.Generation == GenRefused:
		return "内容过滤或拒绝"
	case e.Generation == GenConflict:
		return "结束证据冲突"
	case e.StreamEnd == MissingEnd || e.StreamEnd == StreamFailed || e.StreamEnd == Incomplete:
		return "流式中断或未完成"
	case e.OmittedTools > 0:
		return "工具能力受限"
	case e.Result() == "failure":
		return "请求失败"
	case e.Result() == "unknown":
		return "结束未确认"
	}
	if w := e.Wire; w != nil && w.Inbound != "" && w.Inbound != "unset" && w.Inbound != "unknown" && w.Inbound != "other" {
		for _, a := range w.Attempts {
			if !a.Relay && a.Effort != "" && a.Effort != "unknown" && a.Effort != "other" && a.Effort != w.Inbound {
				return "推理档位变化"
			}
		}
	}
	if a := e.Audit; a != nil {
		if a.Different || a.Changed {
			return "返回模型标识变化"
		}
		if a.Invalid || a.TotalMismatch || a.TextGap != nil {
			return "Token 计量待核对"
		}
	}
	return ""
}
