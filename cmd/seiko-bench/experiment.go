package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"time"

	exp "github.com/yyy144250/seikogw/internal/bench/experiment"
	"github.com/yyy144250/seikogw/internal/benchbridge"
)

func experiments(args []string, out, stderr io.Writer) int {
	fail := func(v any) int { fmt.Fprintln(stderr, v); return 2 }
	if len(args) == 0 {
		return fail(help)
	}
	fs := flag.NewFlagSet("experiment", flag.ContinueOnError)
	fs.SetOutput(stderr)
	jsonOut := fs.Bool("json", false, "输出 JSON")
	allow := fs.Bool("allow-codex", false, "允许本机 Codex 只读连接回环模拟服务")
	if fs.Parse(args[1:]) != nil || fs.NArg() != 1 {
		return fail(help)
	}
	b, err := readSmall(fs.Arg(0))
	if err != nil {
		return fail(err)
	}
	var e exp.Experiment
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	switch args[0] {
	case "plan", "run":
		p, err := exp.Parse(bytes.NewReader(b))
		if err != nil {
			return fail(err)
		}
		if args[0] == "plan" {
			if *jsonOut {
				if err := enc.Encode(p); err != nil {
					return fail(err)
				}
			} else {
				printPlan(out, p)
				for _, t := range p.Trials {
					fmt.Fprintln(out, t.ID, t.Task, t.Base, t.Repeat, t.Effort)
				}
			}
			return 0
		}
		if p.Config.Mode == "codex-loopback" && !*allow {
			return fail("本机模拟服务已限定为回环。启动真实 CLI 需要 run -allow-codex")
		}
		var runner exp.Runner = benchbridge.Runner{}
		if p.Config.Mode == "mock" {
			runner = exp.Mock{}
		}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()
		e, err = exp.Execute(ctx, ".", p, runner)
		if err != nil {
			return fail(err)
		}
	case "report":
		file, err := exp.Decode(b)
		if err != nil {
			return fail(err)
		}
		e = file.Experiment
	default:
		return fail(help)
	}
	report, err := exp.Summarize(e)
	if err != nil {
		return fail(err)
	}
	if *jsonOut {
		if err := enc.Encode(report); err != nil {
			return fail(err)
		}
	} else {
		printReport(out, report)
	}
	s := report.Summary
	if (s.Comparable != s.Planned && e.Plan.Config.Mode != "mock") || s.Infrastructure+s.Environment+s.BuildFailed+s.Unverified+s.Canceled+s.Unstarted+s.Timeout+s.Review > 0 {
		return 2
	}
	if s.Failed > 0 {
		return 1
	}
	return 0
}

func printPlan(w io.Writer, p exp.Plan) {
	c := p.Config
	mode := map[string]string{"loopback": "模拟客户端与固定上游", "mock": "固定补丁，无请求", "codex-loopback": "真实 CLI 与固定模拟上游", "synthetic": "合成差异，故意替换补丁"}[c.Mode]
	fmt.Fprintf(w, "SeikoBench · %s · %s · %s\n%s %s · %s · %s · medium → high · %s\n计划 %d 轮 · 每轮最多 %d 请求 · 总上限 %d · 超时 %ds/轮 · 并发 %d\n", p.ID, c.Mode, mode, c.Agent, c.AgentVersion, c.Model, c.Route, c.Order, len(p.Trials), c.RequestLimit, p.RequestBudget, c.TimeoutSeconds, c.Parallel)
}

func duration(n *int64) string {
	if n == nil {
		return "未测量"
	}
	return time.Duration(*n).String()
}
func tokens(n *int64) string {
	if n == nil {
		return "未知"
	}
	return fmt.Sprint(*n)
}
func printReport(w io.Writer, r exp.Report) {
	e, s := r.Experiment, r.Summary
	printPlan(w, e.Plan)
	fmt.Fprintf(w, "工程可比 %d · 独立生成已核实 %d · 环境 %d · 基础设施 %d · 构建失败 %d · 排除追踪 %d · %s\n", s.EngineeringComparable, s.Independent, s.Environment, s.Infrastructure, s.BuildFailed, s.ExcludedTraces, strings.Join(s.Warnings, ", "))
	fmt.Fprintf(w, "已执行 %d · 通过 %d · 失败 %d · 取消 %d · 超时 %d · 待审 %d · 未执行 %d · 未核实 %d · 配对可比 %d 轮\n", s.Executed, s.Passed, s.Failed, s.Canceled, s.Timeout, s.Review, s.Unstarted, s.Unverified, s.Comparable)
	fmt.Fprintf(w, "墙钟 %s · 请求 %d · 上游尝试 %d · 模拟上报 Token %s · 缺失 %d 次 · 费用未知（无真实计价）\n", duration(e.ElapsedNS), s.Requests, s.Attempts, tokens(s.ReportedTokens), s.MissingUsage)
	fmt.Fprintln(w, "仅验证实验管线和参数传递，无法推断模型内部计算量或能力。")
	for _, g := range s.Groups {
		fmt.Fprintf(w, "%s %s · 通过 %d/%d · 首轮 %s\n", g.Task, g.Effort, g.Passed, g.Planned, g.First)
	}
	for _, v := range e.Results {
		t, g := v.Trial, v.Generation
		var elapsed *int64
		checks := "未验收"
		if a := v.Evaluation; a != nil {
			elapsed = &a.ElapsedNS
			n := 0
			for _, ok := range a.Checks {
				if ok {
					n++
				}
			}
			checks = fmt.Sprintf("%s %d/%d", a.Status, n, len(a.Assertions))
		}
		fmt.Fprintf(w, "%s %s #%d %s · %s %s · 生成 %s · 验收 %s", t.ID, t.Task, t.Repeat, t.Effort, v.State, checks, duration(g.ElapsedNS), duration(elapsed))
		if g.Problem != "" {
			fmt.Fprintf(w, " · %q", g.Problem)
		}
		fmt.Fprintln(w)
		if tr := g.Trace; tr != nil {
			i := 0
			for j, q := range tr.Requests {
				usage := "未知"
				if q.Usage.Known() {
					usage = fmt.Sprintf("%d+%d", q.Usage.Input, q.Usage.Output)
				}
				fmt.Fprintf(w, "  请求 %d · 入口 %s/%s · 模拟 Token %s · 尝试 %d", j+1, q.Model, q.Wire.Inbound, usage, q.Attempts)
				for _, a := range q.Wire.Attempts {
					recv := "未知"
					if i < len(tr.Received) {
						recv = tr.Received[i].Model + "/" + tr.Received[i].Effort
					}
					i++
					fmt.Fprintf(w, " · %s %d %s → 接收 %s", a.Protocol, a.Status, a.Effort, recv)
				}
				fmt.Fprintln(w)
			}
		}
	}
	for _, p := range s.Pairs {
		c := p.Engineering
		fmt.Fprintf(w, "生成条件缺口 %v · 计量 %s · 时间 %s · ", p.GenerationGaps, p.Metering, p.Timing)
		fmt.Fprintf(w, "%s #%d · %s", p.Task, p.Repeat, c.Confidence)
		if c.Diff != nil {
			fmt.Fprintf(w, " · 断言修复 %d · 回归 %d", c.Diff.Fixed, c.Diff.Regressed)
		} else {
			fmt.Fprintf(w, " · %q", strings.Join(c.Reasons, ", "))
		}
		fmt.Fprintln(w)
	}
}
