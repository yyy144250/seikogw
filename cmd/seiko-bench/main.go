package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/yyy144250/seikogw/internal/bench"
)

func run(args []string, out, stderr io.Writer) int {
	if len(args) > 0 {
		switch args[0] {
		case "experiment":
			return experiments(args[1:], out, stderr)
		case "list", "show", "check", "prepare", "run", "compare":
			return tasks(args, out, stderr)
		}
	}
	fs := flag.NewFlagSet("seiko-bench", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "输出 JSON 对比结果")
	fs.Usage = func() { fmt.Fprintln(stderr, help) }
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if fs.NArg() != 3 {
		fs.Usage()
		return 2
	}
	var inputs [3]*os.File
	for i, path := range fs.Args() {
		f, err := os.Open(path)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		defer f.Close()
		inputs[i] = f
	}
	r, err := bench.Compare(inputs[0], inputs[1], inputs[2])
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if *asJSON {
		if err := json.NewEncoder(out).Encode(r); err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
	} else {
		fmt.Fprintln(out, "旧版日志仅比较断言，实验条件未核实")
		printDiff(out, r)
	}
	if r.After < len(r.Rows) {
		return 1
	}
	return 0
}
func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func printDiff(out io.Writer, r bench.Report) {
	fmt.Fprintf(out, "SeikoBench · 基线 %d/%d → 候选 %d/%d · 修复 %d 项 · 回退 %d 项\n", r.Before, len(r.Rows), r.After, len(r.Rows), r.Fixed, r.Regressed)
	for _, v := range r.Rows {
		msg := "未变化"
		switch {
		case v.Before && !v.After:
			msg = "回退"
		case !v.Before && v.After:
			msg = "修复"
		}
		fmt.Fprintln(out, mark(v.Before), "→", mark(v.After), msg, v.Test)
	}
}
