package main

// codex_account.go 把 Codex 登录身份和额度查询转给内部包，结果只用于页面展示。

import "github.com/yyy144250/seikogw/internal/codexaccount"

// CodexAccount 读取本机 Codex 登录身份和额度快照。
func (d *Desktop) CodexAccount() (codexaccount.Snapshot, error) { return codexaccount.Read() }
