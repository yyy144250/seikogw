// Package localfile 用原子替换读写本机 JSON 配置，文件不存在时视为空配置。
package localfile

// file.go 读取缺失文件时返回空结果，写入时先写临时文件再替换，避免半截内容。

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Read 读取 JSON 文件。文件不存在时保持目标值为空，不视为错误。
func Read(path string, v any) error {
	b, e := os.ReadFile(path)
	if errors.Is(e, os.ErrNotExist) {
		return nil
	}
	if e != nil {
		return e
	}
	return json.Unmarshal(b, v)
}

// Write 把值格式化成 JSON 后原子写入目标路径。
func Write(path string, v any) error {
	b, e := json.MarshalIndent(v, "", "  ")
	if e != nil {
		return e
	}
	return Replace(path, b)
}

// Replace 先写入同目录临时文件，再替换目标文件。
func Replace(path string, b []byte) error {
	dir := filepath.Dir(path)
	if e := os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(dir, ".seikogw-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	if err := f.Close(); err != nil {
		return err
	}
	if e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}
