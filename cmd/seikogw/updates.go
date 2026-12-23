package main

// updates.go 向桌面页提供版本号、更新检查和打开发布页，下载和替换由用户决定。

import (
	"errors"
	"runtime"

	"github.com/yyy144250/seikogw/internal/updates"
)

func desktopArch() string {
	if runtime.GOARCH == "amd64" {
		return "x86_64"
	}
	return runtime.GOARCH
}

// AppVersion 返回当前程序版本。开发构建默认为 dev。
func (d *Desktop) AppVersion() string { return version }

// CheckUpdate 查询是否有适合本机架构的新版本。
func (d *Desktop) CheckUpdate() (updates.Result, error) { return updates.Check(version, desktopArch()) }

// OpenRelease 在系统浏览器打开发布页或指定安装包。
func (d *Desktop) OpenRelease(tag, format string) error {
	if d.browser == nil {
		return errors.New("请在桌面端打开更新")
	}
	if tag == "" && format == "" {
		return d.browser(updates.Page)
	}
	link, err := updates.Link(tag, desktopArch(), format)
	if err != nil {
		return err
	}
	return d.browser(link)
}
