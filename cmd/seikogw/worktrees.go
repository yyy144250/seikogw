package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

type checkTrees struct {
	root, base, rev string
	dirs            [2]string
}

func treeGit(ctx context.Context, root string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", root, "-c", "core.hooksPath=/dev/null", "-c", "core.fsmonitor=false"}, args...)...)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_TERMINAL_PROMPT=0"}
	return cmd.Output()
}
func newCheckTrees(ctx context.Context, root, rev string) (*checkTrees, error) {
	if _, head, e := checkoutRevision(root); e != nil || head != rev {
		return nil, errors.New("仓库提交已变化")
	}
	base, e := os.MkdirTemp("", "SeikoGW-checks-")
	if e != nil {
		return nil, e
	}
	t := &checkTrees{root: root, base: base, rev: rev}
	for i, name := range []string{"test", "review"} {
		path := filepath.Join(base, name)
		if _, e = treeGit(ctx, root, "worktree", "add", "--detach", path, rev); e != nil {
			return nil, errors.Join(errors.New("无法创建独立工作区"), t.close())
		}
		t.dirs[i] = path
	}
	return t, nil
}

// Only remove clean, unchanged checkouts created by this process.
func (t *checkTrees) close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for i, path := range t.dirs {
		if path == "" {
			continue
		}
		if _, head, e := checkoutRevision(path); e != nil || head != t.rev {
			continue
		}
		if _, e := treeGit(ctx, path, "symbolic-ref", "-q", "HEAD"); e == nil {
			continue
		}
		if b, e := treeGit(ctx, path, "status", "--porcelain", "--ignored", "--untracked-files=all"); e != nil || len(b) > 0 {
			continue
		}
		if _, e := treeGit(ctx, t.root, "worktree", "remove", path); e == nil {
			t.dirs[i] = ""
		}
	}
	if os.Remove(t.base) != nil {
		return errors.New("工作区未清理，请手动检查 " + t.base)
	}
	return nil
}
