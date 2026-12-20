// Package credential 把系统凭证库与路由、数据库隔离。
package credential

import (
	"errors"
	"github.com/google/uuid"
)

type Keychain struct{}

// 将凭证绑定到原始地址。单独修改数据库中的 URL 不能把密钥转发给另一台服务器。
func account(ref, url string) (string, error) {
	id, err := uuid.Parse(ref)
	if err != nil || id.String() != ref || url == "" {
		return "", errors.New("invalid keychain reference")
	}
	return ref + "@" + url, nil
}
