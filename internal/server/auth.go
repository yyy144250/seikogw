package server

import (
	"crypto/subtle"
	"net/http"
	"strings"
)

// validGatewayKey 检查客户端发给网关的 Bearer Key。
func validGatewayKey(r *http.Request, expectedKey string) bool {
	// 保留当前规则：未配置 SEIKOGW_KEY 时允许访问。
	if expectedKey == "" {
		return true
	}
	scheme, key, _ := strings.Cut(r.Header.Get("Authorization"), " ")
	if !strings.EqualFold(scheme, "Bearer") {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(key), []byte(expectedKey)) == 1
}
