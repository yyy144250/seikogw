// Package insight 只接收白名单中的计量字段，不持久化对话、请求头或代码文件。
package insight

// event.go 定义用量事件和费用估算。缓存和推理是子集，不能再累加进总量。

type Event struct {
	SourceKind    string  // 来源类型：api、subscription 或 anonymous
	AccountRef    string  // 脱敏后的账号引用，不含密钥原文
	Failure       string  // 失败时的固定标签，不含上游原文
	Protocol      string  // 实际发给上游的路径，例如 /v1/chat/completions
	OmittedTools  int     // 转换时省略的可选工具声明数量
	Project       string  // 关联仓库的目录名。未关联时为空
	Revision      string  // 关联时的 Git HEAD
	Alert         string  // 诊断提示。没有异常时为空
	Growth        int64   // 相对同会话上一条已知输入的 Token 增量
	Repeats       int     // 参数和结果都与历史相同的工具调用次数
	NewTools      int     // 本条记录中首次出现的工具调用数
	RepeatedBytes int     // 重复工具结果的字节数
	Carried       int     // 历史中已经出现过、本轮再次携带的工具调用数
	Requested     []Tool  // 模型本轮新提出的工具调用摘要
	Tools         []Tool  // 请求中可见的工具调用与结果摘要
	Task          Task    // 请求开始时锁定的任务快照
	Session       string  // 会话标识摘要。没有可靠来源时为空
	Response      string  // 上游响应 ID 的摘要
	Parent        string  // previous_response_id 的摘要，用于串联会话
	Cached        int64   // 输入中的缓存读取 Token，已包含在 Input 内
	Reasoning     int64   // 输出中的推理 Token，已包含在 Output 内
	Price         Price   // 结算时使用的单价快照
	Priced        bool    // 用量已知且至少配置了一项单价
	Cost          float64 // 按单价快照估算的美元费用
	Known         bool    // 上游报告了可用的累计用量
	ID            string  // 本次客户端请求的唯一 ID，重试共用
	Path          string  // 客户端调用的入口路径
	Model         string  // 客户端请求的模型名或别名
	Upstream      string  // 实际发给上游的模型名
	At            int64   // 请求开始时间，Unix 毫秒
	Provider      int64   // 实际选中的供应商 ID。订阅线路为 -2
	Input         int64   // 上游报告的输入 Token，含缓存读取
	Output        int64   // 上游报告的输出 Token，含推理
	Status        int     // 最终返回给客户端的 HTTP 状态
	Attempts      int     // 含首次调用在内的上游尝试次数
	DurationMS    float64 // 请求总耗时，毫秒
	FirstMS       float64 // 首段有效输出耗时，毫秒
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
