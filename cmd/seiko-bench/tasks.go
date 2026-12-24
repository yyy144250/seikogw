package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/yyy144250/seikogw/benchmarks"
	"github.com/yyy144250/seikogw/internal/bench"
	"github.com/yyy144250/seikogw/internal/bench/local"
)

const help = `seiko-bench experiment plan|run|report [-json] FILE
seiko-bench list
seiko-bench show|check TASK
seiko-bench prepare TASK NEW_DIR
seiko-bench run [-json] [-trust-a SHA256] [-trust-b SHA256] TASK A [B]
seiko-bench compare [-json] A.json B.json
seiko-bench [-json] 清单.json 基线.jsonl 候选.jsonl
仅从可信仓库根目录运行。候选可用内置名或经审核的补丁路径。
-trust-a/-trust-b 确认已审核且信任对应文件内容。会执行代码，临时目录不提供安全沙箱。`

func tasks(args []string, out, stderr io.Writer) int {
	fail := func(err error) int { fmt.Fprintln(stderr, err); return 2 }
	op := args[0]
	flags := flag.NewFlagSet(op, flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { fmt.Fprintln(stderr, help) }
	var asJSON bool
	var trust [2]string
	if op == "run" || op == "compare" {
		flags.BoolVar(&asJSON, "json", false, "输出 JSON")
	}
	if op == "run" {
		flags.StringVar(&trust[0], "trust-a", "", "已审阅补丁 A 的 SHA256")
		flags.StringVar(&trust[1], "trust-b", "", "已审阅补丁 B 的 SHA256")
	}
	if err := flags.Parse(args[1:]); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	a := flags.Args()
	invalid := func() int { flags.Usage(); return 2 }
	switch op {
	case "list":
		if len(a) != 0 {
			return invalid()
		}
		dirs, _ := benchmarks.Files.ReadDir(".")
		for _, d := range dirs {
			if d.IsDir() {
				fmt.Fprintln(out, d.Name())
			}
		}
		return 0
	case "compare":
		if len(a) != 2 {
			return invalid()
		}
		var pair [2]local.Run
		for i, path := range a {
			b, err := readSmall(path)
			if err != nil {
				return fail(err)
			}
			if err := json.Unmarshal(b, &pair[i]); err != nil {
				return fail(fmt.Errorf("无法核实单次记录 · %w", err))
			}
			if pair[i].Version != 1 {
				return fail(errors.New("需要 run -json 生成的单次实验记录"))
			}
		}
		return present(out, asJSON, pair[:])
	case "check", "show":
		if len(a) != 1 {
			return invalid()
		}
		e, err := bench.Load(benchmarks.Files, a[0])
		if err != nil {
			return fail(err)
		}
		names := []string{"base"}
		files, _ := fs.Glob(benchmarks.Files, e.Task.ID+"/*.patch")
		for _, p := range files {
			names = append(names, strings.TrimSuffix(strings.TrimPrefix(p, e.Task.ID+"/"), ".patch"))
		}
		fmt.Fprintf(out, "%s v%d · 清单有效 · %d 项断言 · 候选 %s\n", e.Task.ID, e.Task.Revision, len(e.Suite.Tests), strings.Join(names, ", "))
		if op == "show" {
			t := e.Task
			fmt.Fprintf(out, "%s\n起点 %s\n%s · 限时 %d 秒\n允许修改 %s\n其他文件全部保护\n", t.Brief, t.Base, t.Environment, t.TimeoutSeconds, strings.Join(t.Editable, ", "))
		}
		return 0
	}
	if op == "prepare" && len(a) != 2 || op == "run" && (len(a) < 2 || len(a) > 3 || len(a) == 2 && trust[1] != "") {
		return invalid()
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	s, err := local.Prepare(ctx, ".", a[0])
	if err != nil {
		return fail(err)
	}
	if op == "prepare" {
		if err := s.Materialize(a[1]); err != nil {
			return fail(err)
		}
		fmt.Fprintln(out, "已导出不含 Git 历史的快照", a[1])
		return 0
	}
	candidates := make([]local.Candidate, len(a)-1)
	for i, name := range a[1:] {
		if trust[i] == "" {
			candidates[i], err = s.Candidate(name)
		} else {
			var b []byte
			if b, err = readSmall(name); err == nil {
				candidates[i], err = local.ReviewedPatch(b, trust[i])
			}
		}
		if err != nil {
			return fail(err)
		}
	}
	var runs []local.Run
	for _, c := range candidates {
		runs = append(runs, s.Record(ctx, c))
	}
	return present(out, asJSON, runs)
}

func readSmall(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	const limit = 2 << 20
	b, err := io.ReadAll(io.LimitReader(f, limit+1))
	if len(b) > limit {
		return nil, errors.New("文件超过 2 MiB")
	}
	return b, err
}

func present(out io.Writer, asJSON bool, runs []local.Run) int {
	var result any = runs[0]
	var comparison local.Comparison
	code := 0
	if len(runs) == 2 {
		comparison = local.CompareRuns(runs[0], runs[1])
		result = struct {
			Runs []local.Run `json:"runs"`
			local.Comparison
		}{runs, comparison}
		if comparison.Confidence != local.Comparable {
			code = 2
		}
	}
	last := runs[len(runs)-1]
	if code == 0 && last.Status != local.Passed {
		code = 2
		if last.Status == local.Failed {
			code = 1
		}
	}
	if asJSON {
		if json.NewEncoder(out).Encode(result) != nil {
			return 2
		}
		return code
	}
	for i, r := range runs {
		c := r.Conditions
		fmt.Fprintf(out, "%c · %s v%d · 起点 %s · 规则 v%d · %s\n", 'A'+i, c.TaskID, c.TaskRevision, c.Base, c.RuleRevision, c.Toolchain)
		fmt.Fprintf(out, "  %s · %.12s · %s · 本地验收耗时 %s\n", r.Candidate, r.PatchSHA256, r.Status, time.Duration(r.ElapsedNS).Round(time.Millisecond))
		if len(r.Changed) > 0 {
			fmt.Fprintln(out, "  改动", strings.Join(r.Changed, ", "))
		}
		if r.Hint != "" {
			fmt.Fprintln(out, " ", r.Hint)
		}
		if len(runs) == 1 || comparison.Diff == nil {
			for _, test := range r.Assertions {
				if ok, found := r.Checks[test]; found {
					fmt.Fprintln(out, mark(ok), test)
				}
			}
		}
	}
	if len(runs) == 2 {
		if comparison.Diff == nil {
			fmt.Fprintln(out, "不可直接比较", comparison.Confidence, strings.Join(comparison.Reasons, "、"))
		} else {
			fmt.Fprintln(out, "验收条件一致 · 仅比较正确性")
			printDiff(out, *comparison.Diff)
		}
	}
	return code
}
func mark(ok bool) string {
	if ok {
		return "通过"
	}
	return "失败"
}
