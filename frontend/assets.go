//go:build desktop

package frontend

import "embed"

// 只把 Vite 构建结果嵌入桌面程序，CLI 不需要安装前端依赖。
//
//go:embed all:dist
var Assets embed.FS
