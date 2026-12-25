// Package insight 只接收白名单中的计量字段，不持久化对话、请求头或代码文件。
package insight

import "github.com/yyy144250/seikogw/internal/trace"

type Attempt struct {
	Account, Model           string
	Priority, Weight, Status int
}
type Discrepancy struct {
	Field        string
	Value, Limit float64
}
type Audit struct {
	TextTokens                                           int64        `json:",omitempty"`
	TextGap                                              *Discrepancy `json:",omitempty"`
	Detail                                               *Discrepancy `json:",omitempty"`
	Total                                                *Discrepancy `json:",omitempty"`
	Reported, Different, Changed, Invalid, TotalMismatch bool
}
type Event struct {
	FailureCode string   `json:",omitempty"`
	Problem     *Problem `json:",omitempty"` // Derived when displaying a journal row.

	Purpose           string       `json:",omitempty"`
	PurposeSource     string       `json:",omitempty"`
	ConfiguredWindow  int          `json:",omitempty"`
	LauncherRevision  string       `json:",omitempty"`
	ExpectedModel     string       `json:",omitempty"`
	Outcome           string       `json:",omitempty"` // Recomputed on read, never trust stored classifications.
	Generation        string       `json:",omitempty"` // Normalized provider stop reason, independent of stream framing.
	StreamEnd         StreamEnd    `json:",omitempty"`
	StreamRequested   *bool        `json:",omitempty"` // nil for records predating capture
	Wire              *trace.Trace `json:",omitempty"`
	ReasoningReported bool         `json:",omitempty"`
	Audit             *Audit       `json:",omitempty"`
	Inbound, Adapted  *Shape       `json:",omitempty"`
	CacheReported     bool         `json:",omitempty"`
	CacheWrite        *int64       `json:",omitempty"` // Subset of input, never added again.

	OriginDevice                              string `json:",omitempty"` // 仅由验证过的设备授权设置，空表示本机
	RelayOnly                                 bool   `json:",omitempty"` // 仅中转的请求不重复汇入跨机账单
	Client                                    string
	CodexBuiltin                              bool `json:",omitempty"`
	Route                                     []Attempt
	SourceKind, AccountRef                    string
	Failure                                   string
	Protocol                                  string
	OmittedTools                              int
	Project, Revision                         string
	ProjectID                                 string `json:",omitempty"`
	ProjectSource                             string `json:",omitempty"`
	Alert                                     string
	Growth                                    int64
	Repeats, NewTools, RepeatedBytes, Carried int
	Requested                                 []Tool
	Tools                                     []Tool
	Task                                      Task
	Session, Response, Parent                 string
	Cached, Reasoning                         int64
	Price                                     Price
	Priced                                    bool
	Cost                                      float64
	Known                                     bool
	ID, Path, Model, Upstream                 string
	At, Provider, Input, Output               int64
	Status, Attempts                          int
	DurationMS, FirstMS                       float64
}
type Sink interface{ Record(Event) }

// 单位为每百万 Token 的美元价格。缓存、推理是子集，不能再次累加到总量。
type Price struct {
	Input  float64 // 每百万普通输入 Token 的美元单价
	Cache  float64 // 每百万缓存读取 Token 的美元单价
	Output float64 // 每百万输出 Token 的美元单价
}

// Estimate 按普通输入、缓存读取和输出单价估算美元费用。
func (p Price) Estimate(in, cached, out int64) float64 {
	return (float64(in-cached)*p.Input + float64(cached)*p.Cache + float64(out)*p.Output) / 1e6
}
