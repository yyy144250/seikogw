// Package insight 只接收白名单中的计量字段，不持久化对话、请求头或代码文件。
package insight

type Event struct {
	Known                       bool
	ID, Path, Model, Upstream   string
	At, Provider, Input, Output int64
	Status, Attempts            int
	DurationMS, FirstMS         float64
}
type Sink interface{ Record(Event) }
