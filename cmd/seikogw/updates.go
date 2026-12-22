package main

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
func (d *Desktop) AppVersion() string                   { return version }
func (d *Desktop) CheckUpdate() (updates.Result, error) { return updates.Check(version, desktopArch()) }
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
