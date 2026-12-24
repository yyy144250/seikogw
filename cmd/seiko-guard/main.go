package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/yyy144250/seikogw/internal/guard"
)

func run(args []string, out, stderr io.Writer) int {
	fs := flag.NewFlagSet("seiko-guard", flag.ContinueOnError)
	fs.SetOutput(stderr)
	limit := fs.Int("max-growth", -1, "允许指令和工具定义合计增长的 JSON 字节数，默认只报告")
	machine := fs.Bool("json", false, "输出 JSON")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "seiko-guard [选项] 基线请求.json 候选请求.json")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if fs.NArg() != 2 || *limit < -1 {
		fs.Usage()
		return 2
	}
	a, err := os.Open(fs.Arg(0))
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	defer a.Close()
	b, err := os.Open(fs.Arg(1))
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	defer b.Close()
	r, err := guard.Compare(a, b)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if *machine {
		if err := json.NewEncoder(out).Encode(r); err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
	} else {
		fmt.Fprintf(out, "SeikoGuard · 紧凑 JSON 字节\n指令 %d → %d · 工具定义 %d → %d · 合计变化 %+d B\n", r.Before.Instructions, r.After.Instructions, r.Before.Tools, r.After.Tools, r.Growth)
	}
	if *limit >= 0 && r.Growth > *limit {
		fmt.Fprintf(stderr, "增长 %d B 超过上限 %d B\n", r.Growth, *limit)
		return 1
	}
	return 0
}
func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
