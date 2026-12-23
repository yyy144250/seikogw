package config

// source.go 用来源类型和账号引用标识凭证槽位，统计时不依赖当前密钥原文。

import (
	"crypto/sha256"
	"fmt"
	"strconv"
)

// SourceRef identifies a credential slot without depending on its current secret.
// ProviderID and Model remain on Target to preserve existing route policies.
const PlanProvider int64 = -2

// SourceRef 标识一次请求实际使用的凭证槽位。
type SourceRef struct {
	Kind    string // api、subscription 或 anonymous
	Account string // 脱敏账号引用。免密访问时为空
}

// APISource 标识一家供应商下的一把 API 密钥。key 为 0 表示免密访问。
func APISource(provider, key int64) SourceRef {
	if key == 0 {
		return SourceRef{Kind: "anonymous"}
	}
	return SourceRef{"api", strconv.FormatInt(provider, 10) + "/" + strconv.FormatInt(key, 10)}
}

// PlanSource 用订阅配置的摘要标识账号，避免把原始配置 ID 写入统计。
func PlanSource(profile string) SourceRef {
	sum := sha256.Sum256([]byte(profile))
	return SourceRef{"subscription", fmt.Sprintf("%x", sum[:12])}
}
