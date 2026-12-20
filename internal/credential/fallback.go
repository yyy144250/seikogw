//go:build !darwin || !cgo

package credential

import "errors"

// 不支持系统钥匙串时仍可使用环境变量，绝不自动写入明文文件。
var unavailable = errors.New("macOS Keychain requires darwin and cgo")

func (Keychain) Put(string, string, string) error   { return unavailable }
func (Keychain) Get(string, string) (string, error) { return "", unavailable }
func (Keychain) Delete(string, string) error        { return unavailable }
