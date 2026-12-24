package local

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/yyy144250/seikogw/internal/bench"
)

type Status string

const (
	Passed         Status = "passed"
	Failed         Status = "failed"
	PatchError     Status = "patch_error"
	Protected      Status = "protected_change"
	BuildError     Status = "build_error"
	Environment    Status = "environment_unavailable"
	Infrastructure Status = "infrastructure_error"
	Timeout        Status = "timeout"
	Canceled       Status = "canceled"
	Incomplete     Status = "insufficient_evidence"
)

type Outcome struct {
	toolchain string
	Status    Status          `json:"status"`
	Changed   []string        `json:"changed,omitempty"`
	Checks    map[string]bool `json:"checks,omitempty"`
	Hint      string          `json:"hint,omitempty"`
}

func issue(status Status, hint string) Outcome { return Outcome{Status: status, Hint: hint} }

// Execute runs only compiled-in fixtures. Keep the private Go environment
// outside the source tree and restore neither sources nor logs to the caller.
func (s Snapshot) Execute(parent context.Context, c Candidate) (out Outcome) {
	task := s.exercise.Task
	ctx, cancel := context.WithTimeout(parent, time.Duration(task.TimeoutSeconds)*time.Second)
	defer cancel()
	defer func() {
		switch ctx.Err() {
		case context.Canceled:
			out = issue(Canceled, "验收已取消")
		case context.DeadlineExceeded:
			out = issue(Timeout, "超过单次验收时限")
		}
	}()
	root, err := os.MkdirTemp("", "seiko-bench-")
	if err != nil {
		return issue(Environment, "无法创建临时目录")
	}
	defer func() {
		if os.RemoveAll(root) != nil {
			out = issue(Infrastructure, "临时目录清理失败")
		}
	}()
	dir := filepath.Join(root, "src")
	if s.Materialize(dir) != nil {
		return issue(Infrastructure, "快照写入失败")
	}
	changed, err := s.apply(ctx, dir, c)
	switch {
	case errors.Is(err, errPatch):
		return issue(PatchError, err.Error())
	case errors.Is(err, errProtected):
		return issue(Protected, err.Error())
	case err != nil:
		return issue(Infrastructure, "检查工作区失败")
	}
	defer func() { out.Changed = changed }()
	pkg := filepath.Join(dir, task.Acceptance.Directory)
	// Inject checks after patch validation. Never replace a file from the exercise.
	test := filepath.Join(pkg, "seikobench_acceptance_test.go")
	if _, err := os.Lstat(test); !os.IsNotExist(err) || os.WriteFile(test, s.exercise.Acceptance, 0600) != nil {
		return issue(Infrastructure, "验收文件冲突或写入失败")
	}
	before, err := inventory(dir)
	if err != nil {
		return issue(Infrastructure, "无法读取验收前快照")
	}
	out = s.runGo(ctx, root, dir, pkg)
	after, err := inventory(dir)
	if err != nil || !maps.Equal(before, after) {
		return issue(Protected, "验收期间源码或测试发生变化")
	}
	return out
}

func goEnv() []string {
	env := []string{"GOWORK=off", "GOENV=off", "GOPROXY=off", "GOTOOLCHAIN=local", "GOSUMDB=off", "GOFLAGS=", "CGO_ENABLED=0"}
	for _, k := range []string{"PATH", "HOME", "USERPROFILE", "SystemRoot", "GOCACHE", "GOMODCACHE", "GOPATH", "TMPDIR", "TEMP", "TMP"} {
		if v := os.Getenv(k); v != "" {
			env = append(env, k+"="+v)
		}
	}
	return env
}

func (s Snapshot) runGo(ctx context.Context, root, dir, pkg string) (out Outcome) {
	env := goEnv()
	info := exec.CommandContext(ctx, Tool(ctx, "go"), "env", "GOCACHE", "GOMODCACHE", "GOVERSION", "GOOS", "GOARCH")
	info.Dir = dir
	info.Env = env
	b, err := info.Output()
	paths := strings.FieldsFunc(string(b), func(r rune) bool { return r == '\r' || r == '\n' })
	if err != nil || len(paths) != 5 {
		return issue(Environment, "未找到本地 Go 工具链或缓存")
	}
	defer func() { out.toolchain = strings.Join(paths[2:], "/") }()
	env = append(env, "GOCACHE="+paths[0], "GOMODCACHE="+paths[1], "HOME="+root, "USERPROFILE="+root, "GOPATH="+filepath.Join(root, "gopath"))
	rule := s.exercise.Task.Acceptance
	bin := filepath.Join(root, "acceptance.test")
	build := exec.CommandContext(ctx, Tool(ctx, "go"), "test", "-c", "-mod=readonly", "-buildvcs=false", "-o", bin, "./"+rule.Directory)
	build.Env = env
	build.Dir = dir
	Control(build)
	if data, err := build.CombinedOutput(); err != nil {
		if unavailable(data) || build.ProcessState == nil {
			return issue(Environment, "请检查本机工具链、依赖缓存及磁盘空间")
		}
		return issue(BuildError, "验收包构建失败，未计入断言结果")
	}
	run := exec.CommandContext(ctx, Tool(ctx, "go"), "tool", "test2json", "-p", s.exercise.Suite.Package, bin, "-test.v=test2json", "-test.run=^"+rule.Test+"$")
	run.Env = env
	run.Dir = pkg
	Control(run)
	data, err := run.Output()
	if run.ProcessState == nil || err != nil && run.ProcessState.ExitCode() != 1 {
		return issue(Infrastructure, "无法启动或完成测试进程")
	}
	out = score(s.exercise.Suite, data, err == nil)
	if out.Status == Incomplete && err != nil && unavailable(data) {
		return issue(Environment, "请检查回环服务权限与本地资源")
	}
	return out
}

func unavailable(data []byte) bool {
	for _, msg := range []string{"GOPROXY=off", "module lookup disabled", "requires go >=", "no space left", "failed to listen on a port", "permission denied", "operation not permitted", "resource temporarily unavailable"} {
		if bytes.Contains(data, []byte(msg)) {
			return true
		}
	}
	return false
}

func score(suite bench.Suite, data []byte, success bool) Outcome {
	checks, err := suite.Read(bytes.NewReader(data))
	if err != nil {
		return issue(Incomplete, "缺少完整、一致的测试事件")
	}
	status := Passed
	for _, pass := range checks {
		if !pass {
			status = Failed
		}
	}
	if (status == Passed) != success {
		return issue(Incomplete, "测试退出码与断言不一致")
	}
	return Outcome{Status: status, Checks: checks}
}
