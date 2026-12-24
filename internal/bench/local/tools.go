package local

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// Tool resolves installed tools for this process only. Finder has a minimal PATH.
type installedTools struct{}

func WithInstalledTools(ctx context.Context) context.Context {
	return context.WithValue(ctx, installedTools{}, true)
}

func Tool(ctx context.Context, name string) string {
	if path, err := exec.LookPath(name); err == nil && filepath.IsAbs(path) {
		return path
	}
	if runtime.GOOS == "darwin" && ctx.Value(installedTools{}) == true {
		home, _ := os.UserHomeDir()
		dirs := []string{"/opt/homebrew/bin", "/usr/local/bin", "/usr/bin"}
		switch name {
		case "go":
			dirs = append(dirs, "/usr/local/go/bin", filepath.Join(home, ".local/go/bin"))
		case "codex":
			dirs = append(dirs, "/Applications/ChatGPT.app/Contents/Resources/codex-cli/CodexCLI.app/Contents/MacOS", "/Applications/Codex.app/Contents/Resources", filepath.Join(home, ".local/bin"))
		}
		for _, d := range dirs {
			if p, err := exec.LookPath(filepath.Join(d, name)); err == nil && filepath.IsAbs(p) {
				return p
			}
		}
	}
	return name
}

func (s Snapshot) CheckDependencies(ctx context.Context) error {
	dir, err := os.MkdirTemp("", "bench-probe-")
	if err != nil {
		return errors.New("无法创建临时目录")
	}
	defer os.RemoveAll(dir)
	root := filepath.Join(dir, "src")
	if err = s.Materialize(root); err != nil {
		return errors.New("无法准备历史源码")
	}
	cmd := exec.CommandContext(ctx, Tool(ctx, "go"), "list", "-mod=readonly", "-buildvcs=false", "-deps", "-test", "./"+s.exercise.Task.Acceptance.Directory)
	cmd.Dir = root
	cmd.Env = goEnv()
	Control(cmd)
	if cmd.Run() != nil {
		return errors.New("请确认 Go 版本及历史 go.sum 对应的模块缓存完整。离线检查未下载依赖")
	}
	return nil
}
