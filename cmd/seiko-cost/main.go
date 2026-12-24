package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/yyy144250/seikogw/internal/cost"
)

func run(args []string, out, stderr io.Writer) int {
	fs := flag.NewFlagSet("seiko-cost", flag.ContinueOnError)
	fs.SetOutput(stderr)
	machine := fs.Bool("json", false, "输出 JSON")
	bill := fs.Float64("bill-usd", 0, "同一 UTC 日、同一范围的 API 账单金额（可选）")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "seiko-cost [选项] 本机摘要.json [其他摘要.json ...]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if fs.NArg() < 1 || fs.NArg() > 32 {
		fs.Usage()
		return 2
	}
	var amount *float64
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "bill-usd" {
			amount = bill
		}
	})
	var readers []io.Reader
	for i, path := range fs.Args() {
		f, err := os.Open(path)
		if err != nil {
			fmt.Fprintf(stderr, "第 %d 份摘要无法打开\n", i+1)
			return 2
		}
		defer f.Close()
		readers = append(readers, f)
	}
	r, err := cost.Reconcile(readers, amount)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if *machine {
		if err := json.NewEncoder(out).Encode(r); err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		return 0
	}
	fmt.Fprintf(out, "SeikoCost · %s UTC · %d 个出口\n请求 %d 次 · 已上报 %d 次 · 已报告 %d Token\n已计价 %d/%d 次", r.Day, r.Exits, r.Requests, r.Known, r.Tokens, r.Priced, r.Requests)
	if r.Estimated == nil {
		fmt.Fprintln(out, " · 无可核对的费用")
	} else {
		fmt.Fprintf(out, " · 估算小计 %.6f USD\n", *r.Estimated)
	}
	if r.Gap != nil {
		fmt.Fprintf(out, "账单 %.6f USD · 账单减已计价小计 %+.6f USD\n", *r.Bill, *r.Gap)
	}
	if r.Priced < r.Requests {
		fmt.Fprintln(out, "存在未计价请求，差额不能归因为多收费。")
	}
	return 0
}
func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
