package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/yyy144250/seikogw/internal/server"
	"github.com/yyy144250/seikogw/internal/store"
)

// Native menus may appear while screen sharing. Never interpolate a raw
// model alias, project name, account, address or client-controlled text.
func menuFamily(name string) string {
	for _, prefix := range []string{"gpt-", "claude-", "gemini-", "deepseek-", "hy4"} {
		if strings.HasPrefix(strings.ToLower(name), prefix) {
			return map[string]string{"gpt-": "GPT", "claude-": "Claude", "gemini-": "Gemini", "deepseek-": "DeepSeek", "hy4": "HY4"}[prefix]
		}
	}
	return ""
}
func menuActivity(running bool, s server.LiveSnapshot) string {
	if !running {
		return "桌面网关未启动"
	}
	title := fmt.Sprintf("网关运行中 · %d 个请求进行中", s.Total)
	if s.Total == 1 && len(s.Calls) == 1 {
		if family := menuFamily(s.Calls[0].Upstream); family != "" {
			title += " · " + family
		}
	}
	return title
}
func menuDaily(day store.DayMeter) (string, string) {
	u := day.Usage
	if u.Requests == 0 {
		return "今日暂无出口请求", "暂无最近调用"
	}
	tokens := "未报告"
	if u.Known > 0 {
		tokens = fmt.Sprintf("%d", u.Input+u.Output)
	}
	usage := fmt.Sprintf("今日 %s Token · %d/%d 有计量 · %d 条提示", tokens, u.Known, u.Requests, u.Issues)
	result := map[string]string{"success": "成功", "canceled": "取消", "failure": "失败"}[day.LatestOutcome]
	if result == "" {
		result = "未确认"
	}
	return usage, fmt.Sprintf("最近调用 · %s · %s", time.UnixMilli(u.Last).Format("15:04:05"), result)
}
