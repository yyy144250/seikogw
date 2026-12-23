// Package agent defines how a client consumes a gateway catalog. Adapters do no I/O.
package agent

// adapter.go 定义客户端如何消费模型目录。适配器只改配置文本，不发起网络请求。

import "github.com/yyy144250/seikogw/internal/catalog"

type Spec struct {
	ID       string // 客户端标识
	Name     string // 显示名
	Protocol string // 该客户端需要的网关协议
	Multiple bool   // 是否允许一次接入多个模型
}
type Binding struct {
	URL    string          // 网关地址
	Token  string          // 该客户端的访问密钥
	Models []catalog.Model // 要写入客户端配置的模型
}
type Adapter interface {
	Spec() Spec
	// Render must preserve unrelated entries and reject conflicting edits.
	// An empty next binding requests removal of the previous managed entries.
	Render(current []byte, previous, next Binding) ([]byte, error)
}
