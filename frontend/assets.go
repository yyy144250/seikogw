//go:build desktop

// Package frontend 在桌面构建中嵌入 Vite 产物，命令行构建不包含前端资源。
package frontend

// assets.go 把 frontend/dist 嵌入桌面程序。命令行构建不依赖这份资源。

import "embed"

// 只把 Vite 构建结果嵌入桌面程序，CLI 不需要安装前端依赖。
//
//go:embed all:dist
var Assets embed.FS
