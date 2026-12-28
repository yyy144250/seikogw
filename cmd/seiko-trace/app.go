package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/yyy144250/seikogw/internal/tracedb"
	"github.com/yyy144250/seikogw/internal/tracehttp"
	"github.com/yyy144250/seikogw/pkg/apptrace"
)

func runApp(args []string) bool {
	if len(args) == 0 {
		return false
	}
	switch args[0] {
	case "init", "price", "serve", "report", "show":
	default:
		return false
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := application(ctx, args, os.Stdout, os.Stderr); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return true
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	return true
}

func application(ctx context.Context, args []string, out, diagnostic io.Writer) error {
	cmd := args[0]
	f := flag.NewFlagSet("seiko-trace "+cmd, flag.ContinueOnError)
	f.SetOutput(diagnostic)
	var scope apptrace.Scope
	var q tracedb.Query
	var asJSON bool
	var trace string
	var p apptrace.Price
	var rotate bool
	var addr, provider, model string
	path := f.String("db", "", "独立的应用记录库，默认读取 SEIKO_TRACE_DB 或本机数据目录")
	if cmd != "serve" {
		f.StringVar(&scope.App, "app", "", "应用标识")
		f.StringVar(&scope.Environment, "env", "", "环境标识")
	}
	switch cmd {
	case "report", "show":
		f.BoolVar(&asJSON, "json", false, "输出 JSON")
		if cmd == "report" {
			f.IntVar(&q.Days, "days", 7, "近 1、7 或 30 天")
			f.StringVar(&q.Name, "name", "", "按操作名精确筛选")
			f.StringVar(&q.Status, "status", "", "按业务结果筛选 ok/error/canceled/unknown")
			f.IntVar(&q.Offset, "offset", 0, "翻页偏移，20 的倍数")
			f.Int64Var(&q.Snapshot, "snapshot", 0, "翻页时沿用报告 snapshot")
			f.Int64Var(&q.To, "to", 0, "翻页时沿用报告 to")
		} else {
			f.StringVar(&trace, "trace", "", "运行的 Trace ID")
		}
	case "init":
		f.BoolVar(&rotate, "rotate", false, "更新应用写入凭证，旧凭证立即失效")
	case "price":
		f.StringVar(&provider, "provider", "", "供应商标识")
		f.StringVar(&model, "model", "", "模型标识")
		f.Float64Var(&p.Input, "input", -1, "普通输入单价，美元 / 百万 Token")
		f.Float64Var(&p.Cached, "cached", -1, "缓存读取单价，美元 / 百万 Token")
		f.Float64Var(&p.Output, "output", -1, "输出单价，美元 / 百万 Token")
	case "serve":
		f.StringVar(&addr, "addr", tracehttp.DefaultAddr, "本机监听 IP:端口")
	}
	if err := f.Parse(args[1:]); err != nil {
		return err
	}
	if f.NArg() != 0 || cmd != "serve" && !scope.Valid() {
		return errors.New("请核对参数并指定 -app 与 -env，使用 -h 查看用法")
	}
	if cmd == "price" && (!p.Valid() || !apptrace.ValidID(provider) || !apptrace.ValidName(model)) {
		return errors.New("请指定供应商、模型和三项非负单价")
	}
	if *path == "" {
		base, err := tracedb.Path()
		if err != nil {
			return err
		}
		*path = base
	}
	db, err := tracedb.Open(*path)
	if err != nil {
		return err
	}
	defer db.Close()
	switch cmd {
	case "report":
		q.Scope = scope
		report, err := db.Report(ctx, q)
		if err != nil {
			return err
		}
		return writeReport(out, report, asJSON)
	case "show":
		detail, err := db.Run(ctx, scope, trace)
		if err != nil {
			return err
		}
		return writeDetail(out, detail, asJSON)
	case "init":
		key, err := db.Register(ctx, scope, rotate)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(out, key)
		return err
	case "price":
		return db.SetPrice(ctx, scope, provider, model, p)
	case "serve":
		c, err := tracehttp.Start(db, addr)
		if err != nil {
			return err
		}
		if _, err = fmt.Fprintln(out, c.Endpoint()); err == nil {
			select {
			case <-ctx.Done():
			case <-c.Done():
			}
		}
		return errors.Join(err, c.Close())
	}
	return errors.New("未知命令")
}
