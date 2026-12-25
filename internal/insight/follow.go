package insight

// CanCompare only accepts a complete wire trace from an attributable grant.
// A single protocol fallback is still one target. Other retries lack per-attempt accounts.
func (e *Event) CanCompare() bool {
	w := e.Wire
	if e.Client == "" || (e.LauncherRevision == "" && e.Task.ID == "") || e.RelayOnly ||
		e.AccountRef == "" || e.Provider == 0 || e.SourceKind == "" || e.Model == "" || e.Upstream == "" ||
		e.Path == "" || e.Protocol == "" || e.StreamRequested == nil || e.StreamEnd == "" ||
		w == nil || w.Truncated || w.Inbound == "" || w.Inbound == "unknown" || w.Inbound == "other" ||
		len(w.Attempts) != e.Attempts || e.Attempts < 1 || e.Attempts > 2 {
		return false
	}
	if e.LauncherRevision != "" && e.ExpectedModel != e.Model {
		return false
	}
	for i, a := range w.Attempts {
		if a.Protocol == "" || a.Relay || a.Effort != w.Inbound || a.Status == 0 || a.Fallback != (i == 1) {
			return false
		}
	}
	if len(w.Attempts) == 2 && w.Attempts[0].Status != 405 && w.Attempts[0].Status != 501 {
		return false
	}
	return w.Attempts[len(w.Attempts)-1].Protocol == e.Protocol
}

// CompareLater is deliberately about observed calls, not the cause of a repair.
func (e *Event) CompareLater(next *Event) (string, string) {
	if e.Purpose != next.Purpose || e.CodexBuiltin != next.CodexBuiltin {
		return "unknown", "请求用途或 Codex 入口发生变化。"
	}
	if !e.CanCompare() || e.Client != next.Client || e.Task.ID != next.Task.ID || e.Model != next.Model || e.OriginDevice != next.OriginDevice || float64(next.At-e.At) <= e.DurationMS {
		return "unknown", "缺少同一入口的独立后续记录。"
	}
	if !next.CanCompare() || next.Result() == "canceled" || next.Result() == "unknown" {
		return "unknown", "最近一次调用被取消、未确认完成或缺少完整证据。"
	}
	same := e.ConfiguredWindow == next.ConfiguredWindow && e.Provider == next.Provider && e.AccountRef == next.AccountRef && e.SourceKind == next.SourceKind &&
		e.Upstream == next.Upstream && e.LauncherRevision == next.LauncherRevision && e.Path == next.Path &&
		e.Protocol == next.Protocol && *e.StreamRequested == *next.StreamRequested &&
		e.Wire.OutputLimit == next.Wire.OutputLimit && e.Wire.Inbound == next.Wire.Inbound && e.Attempts == next.Attempts
	if same {
		for i, a := range e.Wire.Attempts {
			b := next.Wire.Attempts[i]
			if a.Protocol != b.Protocol || a.Fallback != b.Fallback || i == 0 && e.Attempts == 2 && a.Status != b.Status {
				same = false
			}
		}
	}
	if next.Result() == "failure" {
		if same {
			if e.Incident() != next.Incident() {
				return "failed", "后续异常类型变化 · " + next.Incident()
			}
			return "failed", "相同条件下的最近一次调用仍异常，请查看具体原因。"
		}
		return "unknown", "最近一次调用条件已变化，且未成功。"
	}
	if next.Generation == GenTools {
		return "handoff", "已请求调用工具，执行与最终结果待核对。"
	}
	if e.Generation != "" && next.Generation == "" {
		return "unknown", "后续记录缺少生成停止原因。"
	}
	if next.Incident() != "" || next.Wire.OutputLimit == "unknown" {
		return "unknown", "后续请求仍有待核对的证据。"
	}
	a := next.Audit
	if next.Wire.Attempts[next.Attempts-1].Status != next.Status || next.OmittedTools != 0 || a != nil && (a.Different || a.Changed || a.Invalid || a.TotalMismatch || a.TextGap != nil) {
		return "unknown", "后续记录存在需要核对的差异。"
	}
	if e.Provider != next.Provider || e.AccountRef != next.AccountRef || e.SourceKind != next.SourceKind {
		return "changed", "其他来源或账号调用成功，原账号尚未验证。"
	}
	if e.LauncherRevision != next.LauncherRevision {
		return "changed", "另一版启动器调用成功，原配置尚未验证。"
	}
	if !same {
		return "changed", "更换配置、线路或请求条件后成功，原条件尚未验证。"
	}
	return "completed", "同条件最近一次请求已完成，仅说明这一次的结果。"
}
