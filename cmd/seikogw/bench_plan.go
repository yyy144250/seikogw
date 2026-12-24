package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	exp "github.com/yyy144250/seikogw/internal/bench/experiment"
	"github.com/yyy144250/seikogw/internal/bench/local"
	"github.com/yyy144250/seikogw/internal/benchbridge"
)

type benchmarkSession struct {
	mu   sync.Mutex
	repo string
	plan exp.Plan
}

const codexVersion = "0.180.0-alpha.5.1"

func (d *Desktop) BenchChooseRepo() (string, error) {
	if d.chooseRepo == nil {
		return "", errors.New("目录选择不可用")
	}
	path, err := d.chooseRepo()
	if err != nil || path == "" {
		return "", err
	}
	b := &d.bench
	b.mu.Lock()
	defer b.mu.Unlock()
	b.repo = path
	b.plan = exp.Plan{}
	return filepath.Base(path), nil
}

// Only the local UI's explicit form selection can create an executable plan.
func (d *Desktop) BenchPlan(data string) (string, error) {
	var c exp.Config
	if len(data) > 4096 || json.Unmarshal([]byte(data), &c) != nil {
		return "", errors.New("实验配置无效")
	}
	c.Version = 1
	c.Model = "gpt-5"
	c.Route = "local-fixture"
	c.Agent = "mock"
	c.AgentVersion = "1"
	c.Efforts = []string{"medium", "high"}
	if c.Mode == "codex-loopback" {
		c.Agent = "codex"
		c.AgentVersion = codexVersion
	}
	p, err := exp.Build(c, rand.Text())
	if err != nil {
		return "", err
	}
	b := &d.bench
	b.mu.Lock()
	defer b.mu.Unlock()
	b.plan = p
	raw, err := json.Marshal(p)
	return string(raw), err
}

func benchPreflight(ctx context.Context, repo string, c exp.Config) error {
	ctx = local.WithInstalledTools(ctx)
	if repo == "" {
		return errors.New("请先选择包含历史提交的 SeikoGW 仓库")
	}
	if _, err := exec.LookPath(local.Tool(ctx, "git")); err != nil {
		return errors.New("请安装 Git")
	}
	if _, err := exec.LookPath(local.Tool(ctx, "go")); err != nil {
		return errors.New("请安装 Go 1.26 或以上版本")
	}
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return errors.New("请允许本机回环连接")
	}
	l.Close()
	for _, task := range c.Tasks {
		s, err := local.Prepare(ctx, repo, task)
		if err != nil {
			return errors.New("请检查 Git、仓库与历史提交。浅克隆可能缺少 " + task + " 的固定起点")
		}
		if err = s.CheckDependencies(ctx); err != nil {
			return err
		}
	}
	if c.Mode == "codex-loopback" {
		home, err := os.MkdirTemp("", "bench-cli-")
		if err != nil {
			return errors.New("无法创建临时目录")
		}
		defer os.RemoveAll(home)
		cmd := exec.CommandContext(ctx, local.Tool(ctx, "codex"), "--version")
		cmd.Dir = home
		cmd.Env = []string{"HOME=" + home, "CODEX_HOME=" + home, "PATH=" + os.Getenv("PATH"), "HTTPS_PROXY=http://127.0.0.1:1", "HTTP_PROXY=http://127.0.0.1:1"}
		local.Control(cmd)
		v, err := cmd.Output()
		if err != nil || strings.TrimSpace(string(v)) != "codex-cli "+codexVersion {
			return errors.New("当前实验要求 Codex CLI " + codexVersion + "，也可切换到本机回环模拟")
		}
	}
	return nil
}

func (b *benchmarkSession) take(id string, allowCLI bool) (exp.Plan, string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.repo == "" || id == "" || id != b.plan.ID || b.plan.Config.Mode == "codex-loopback" && !allowCLI {
		return exp.Plan{}, "", errors.New("请重新确认仓库、实验计划和 CLI 授权")
	}
	p := b.plan
	b.plan = exp.Plan{}
	return p, b.repo, nil
}

func benchRunner(p exp.Plan) exp.Runner {
	if p.Config.Mode == "mock" {
		return exp.Mock{}
	}
	return benchbridge.Runner{}
}

func (d *Desktop) BenchStart(id string, allowCLI bool) (string, error) {
	p, repo, err := d.bench.take(id, allowCLI)
	if err != nil {
		return "", err
	}
	ctx, stop := context.WithTimeout(context.Background(), time.Minute)
	defer stop()
	if err = benchPreflight(ctx, repo, p.Config); err != nil {
		return "", err
	}
	e, err := exp.Execute(local.WithInstalledTools(context.Background()), repo, p, benchRunner(p))
	if err != nil {
		return "", err
	}
	r, err := exp.Summarize(e)
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(r)
	return string(data), err
}
