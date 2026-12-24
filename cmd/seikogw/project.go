package main

// project.go 在用户选择的目录上建立本机项目身份，提交版本另记，不改 Git 状态。

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Project 允许手动修正历史任务，专属启动器只能在创建时绑定。
// 禁止对普通终端的旧版本补绑，避免误改多个终端的历史记录。
func (d *Desktop) Project(task string, unlink bool) error {
	var label, revision string
	if !unlink {
		if strings.HasPrefix(task, "launcher:") {
			return errors.New("请在客户端接入中按项目启动新终端")
		}
		pick := d.chooseProject
		if pick == nil {
			pick = d.chooseRepo
		}
		if pick == nil {
			return errors.New("请在桌面窗口选择项目")
		}
		dir, err := pick()
		if err != nil || dir == "" {
			return err
		}
		label, revision, err = identifyProject(dir)
		if err != nil {
			return err
		}
	}
	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()
	return db.LinkProject(task, label, revision)
}

func (d *Desktop) RenameProject(id, name string) error {
	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()
	return db.RenameProject(id, name)
}

// A Git common directory identifies all linked worktrees. HEAD belongs to
// the selected working tree and describes only the time of confirmation.
func identifyProject(dir string) (string, string, error) {
	path, err := filepath.EvalSymlinks(dir)
	if err != nil || !filepath.IsAbs(path) {
		return "", "", errors.New("无法确认项目目录")
	}
	name, common, revision, kind := filepath.Base(path), path, "", "directory"
	for root := path; ; root = filepath.Dir(root) {
		_, err = os.Lstat(filepath.Join(root, ".git"))
		if err == nil {
			_, revision, err = checkoutRevision(root)
			if err != nil {
				return "", "", err
			}
			out, err := gitRevisionInfo(root, "--git-common-dir")
			if err != nil {
				return "", "", errors.New("未能确认 Git 仓库位置")
			}
			common = strings.TrimSuffix(string(out), "\n")
			if !filepath.IsAbs(common) {
				common = filepath.Join(root, common)
			}
			common, err = filepath.EvalSymlinks(common)
			if err != nil {
				return "", "", errors.New("未能确认 Git 仓库位置")
			}
			kind, name = "git", filepath.Base(root)
			if filepath.Base(common) == ".git" {
				name = filepath.Base(filepath.Dir(common))
			}
			break
		}
		if !os.IsNotExist(err) {
			return "", "", errors.New("无法检查所在仓库")
		}
		if filepath.Dir(root) == root {
			break
		}
	}
	info, err := os.Stat(common)
	if err != nil || !info.IsDir() {
		return "", "", errors.New("项目目录不可用")
	}
	db, err := openStore()
	if err != nil {
		return "", "", err
	}
	defer db.Close()
	project, err := db.ProjectIdentity(name, kind+":"+projectLocator(common, info))
	return project, revision, err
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
	out, e := gitRevisionInfo(root, "--verify", "HEAD")
	if e != nil {
		return "", "", errors.New("未能读取 HEAD，请确认已有提交")
	}
	return filepath.Base(root), strings.TrimSpace(string(out)), nil
}

func gitRevisionInfo(root string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", root, "rev-parse"}, args...)...)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_OPTIONAL_LOCKS=0"}
	return cmd.Output()
}
