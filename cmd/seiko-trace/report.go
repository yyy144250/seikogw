package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/yyy144250/seikogw/internal/tracedb"
)

func money(cost float64, priced, calls int64) string {
	if priced == 0 {
		return "未知"
	}
	amount := fmt.Sprintf("$%.8g", cost)
	if priced < calls {
		amount += "（部分）"
	}
	return amount
}
func writeReport(out io.Writer, r tracedb.Report, asJSON bool) error {
	if asJSON {
		return json.NewEncoder(out).Encode(r)
	}
	var b strings.Builder
	s := r.Stats
	fmt.Fprintf(&b, "%s / %s · %s 至 %s\n", r.Scope.App, r.Scope.Environment, time.UnixMilli(r.From).Format(time.DateTime), time.UnixMilli(r.To).Format(time.DateTime))
	fmt.Fprintf(&b, "运行 %d 次 · 成功 %d · 失败 %d · 取消 %d · 未知 %d\n", s.Runs, s.OK, s.Error, s.Canceled, s.Unknown)
	fmt.Fprintf(&b, "模型调用 %d 次 · 调用失败 %d · 有用量 %d · 已计价 %d · 遗漏步骤 %d\n", s.Calls, s.ModelErrors, s.Metered, s.Priced, s.Dropped)
	if s.Metered > 0 {
		fmt.Fprintf(&b, "已上报 Token · 输入 %d · 输出 %d", s.Input, s.Output)
		if s.CacheReports > 0 {
			fmt.Fprintf(&b, " · 其中缓存 %d（%d 次）", s.Cached, s.CacheReports)
		}
		if s.ReasoningReports > 0 {
			fmt.Fprintf(&b, " · 其中推理 %d（%d 次）", s.Reasoning, s.ReasoningReports)
		}
		fmt.Fprintln(&b)
	}
	fmt.Fprintf(&b, "已估费用 %s · ", money(s.CostUSD, s.Priced, s.Calls))
	if s.PerSuccessUSD == nil {
		fmt.Fprintln(&b, "每次成功费用未知，请核对业务结果、步骤与计价覆盖")
	} else {
		fmt.Fprintf(&b, "每次成功 $%.8g（筛选范围全部模型费用 ÷ 成功次数）\n", *s.PerSuccessUSD)
	}
	if r.Limited {
		fmt.Fprintln(&b, "分类较多，仅显示部分分组。总计覆盖整个筛选范围。")
	}
	for _, m := range r.Models {
		fmt.Fprintf(&b, "模型 %s / %s · %d 次 · %s\n", m.Provider, m.Name, m.Calls, money(m.CostUSD, m.Priced, m.Calls))
	}
	for _, m := range r.Stages {
		fmt.Fprintf(&b, "调用位置 %s · %d 次 · %s\n", m.Name, m.Calls, money(m.CostUSD, m.Priced, m.Calls))
	}
	for _, row := range r.Rows {
		fmt.Fprintf(&b, "%s  %s  %s  %d ms  %s\n", row.TraceID, row.Name, row.Status, row.DurationMS, money(row.CostUSD, row.Priced, row.Calls))
	}
	if s.Runs > tracedb.PageSize {
		fmt.Fprintf(&b, "固定翻页 · -snapshot %d -to %d，-offset 每页增加 %d\n", r.Snapshot, r.To, tracedb.PageSize)
	}
	_, err := io.WriteString(out, b.String())
	return err
}

func writeDetail(out io.Writer, d tracedb.Detail, asJSON bool) error {
	if asJSON {
		return json.NewEncoder(out).Encode(d)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s / %s · %s (%s) · %s · %d ms · 遗漏 %d 步\n", d.App, d.Environment, d.Name, d.TraceID, d.Status, d.DurationMS, d.Dropped)
	for _, s := range d.Steps {
		fmt.Fprintf(&b, "+%d ms  %s %s  %s  %d ms  id=%s", s.StartMS, s.Kind, s.Name, s.Status, s.DurationMS, s.ID)
		if s.ParentID != "" {
			fmt.Fprintf(&b, " parent=%s", s.ParentID)
		}
		if s.Kind == "model" {
			fmt.Fprintf(&b, "  %s/%s", s.Provider, s.Model)
			if s.Usage == nil {
				fmt.Fprint(&b, " 用量未知")
			} else {
				fmt.Fprintf(&b, " 输入 %d 输出 %d", s.Usage.Input, s.Usage.Output)
			}
			if s.CostUSD != nil {
				fmt.Fprintf(&b, " $%.8g", *s.CostUSD)
			} else {
				fmt.Fprint(&b, " 费用未知")
			}
			if s.RequestID != "" {
				fmt.Fprintf(&b, " request=%s", s.RequestID)
			}
		}
		fmt.Fprintln(&b)
	}
	_, err := io.WriteString(out, b.String())
	return err
}
