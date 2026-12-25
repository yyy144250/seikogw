//go:build desktop

// Package frontend 在桌面构建中嵌入 Vite 产物，命令行构建不包含前端资源。
package frontend

// assets.go 把 frontend/dist 嵌入桌面程序。命令行构建不依赖这份资源。

import (
	"embed"
	"io/fs"
)

// 只把 Vite 构建结果嵌入桌面程序，CLI 不需要安装前端依赖。
//
//go:embed all:dist
var Assets embed.FS

// 插件和主界面分开嵌入，Wails 的静态资源服务器只接触 Assets。
// .gitignore 使只构建 Web 前端的开发环境也可以编译桌面入口。
//
//go:embed all:builtins
var builtins embed.FS

// BuiltinExtensions 由 scripts/builtin-extensions.sh 生成。未生成时目录不存在。
var BuiltinExtensions, _ = fs.Sub(builtins, "builtins/dist")
