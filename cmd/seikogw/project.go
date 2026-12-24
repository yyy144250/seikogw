package main

// project.go 把当前任务关联到用户选定仓库的目录名和 HEAD，不改 Git 状态。

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// 只在用户选定的仓库读取 HEAD，不执行工作区脚本或改动 Git 状态。
func (d *Desktop) Project(task string, unlink bool) error {
	var name, revision string
	if !unlink {
		var e error
		name, revision, e = d.selectedRevision()
		if e != nil || revision == "" {
			return e
		}
	}
	db, e := openStore()
	if e != nil {
		return e
	}
	defer db.Close()
	return db.LinkProject(task, name, revision)
}

func (d *Desktop) selectedRevision() (string, string, error) {
	if d.chooseRepo == nil {
		return "", "", errors.New("请在桌面窗口选择项目")
	}
	root, e := d.chooseRepo()
	if e != nil || root == "" {
		return "", "", e
	}
	return checkoutRevision(root)
}
func checkoutRevision(root string) (string, string, error) {
	if _, e := os.Stat(filepath.Join(root, ".git")); e != nil {
		return "", "", errors.New("请选择含 .git 的仓库根目录")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "-C", root, "rev-parse", "--verify", "HEAD")
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_OPTIONAL_LOCKS=0"}
	out, e := cmd.Output()
	if e != nil {
		return "", "", errors.New("未能读取 HEAD，请确认已有提交")
	}
	return filepath.Base(root), strings.TrimSpace(string(out)), nil
}
