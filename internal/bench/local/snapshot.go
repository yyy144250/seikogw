// Package local prepares source-only copies of reviewed Go exercises.
// A temporary directory separates files, not privileges.
package local

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/yyy144250/seikogw/benchmarks"
	"github.com/yyy144250/seikogw/internal/bench"
)

type Snapshot struct {
	exercise bench.Exercise
	files    map[string][]byte
}
type Candidate struct {
	Name  string
	patch []byte
}

func digest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func (s Snapshot) Candidate(name string) (Candidate, error) {
	if name == "base" {
		return Candidate{Name: name}, nil
	}
	if name == "" || strings.ContainsAny(name, "./\\") {
		return Candidate{}, errors.New("无效候选名")
	}
	patch, err := benchmarks.Files.ReadFile(s.exercise.Task.ID + "/" + name + ".patch")
	if err != nil {
		return Candidate{}, errors.New("没有此内置补丁")
	}
	return Candidate{Name: name, patch: patch}, nil
}

func git(ctx context.Context, dir string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, Tool(ctx, "git"), append([]string{"--no-replace-objects", "-c", "core.hooksPath=/dev/null"}, args...)...)
	cmd.Dir = dir
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_TERMINAL_PROMPT=0", "GIT_CEILING_DIRECTORIES=" + filepath.Dir(dir), "GIT_NO_LAZY_FETCH=1"}
	return cmd
}

// Prepare takes task IDs from the compiled catalog, never a submitted command.
func Prepare(ctx context.Context, repo, id string) (Snapshot, error) {
	var s Snapshot
	e, err := bench.Load(benchmarks.Files, id)
	if err != nil {
		return s, err
	}
	root, err := filepath.Abs(repo)
	if err != nil {
		return s, err
	}
	args := []string{"archive", "--format=tar", e.Task.Base, "--"}
	data, err := git(ctx, root, append(args, e.Task.Sources...)...).Output()
	if err != nil {
		return s, fmt.Errorf("无法导出 %s，请检查 Git 和本地提交历史: %w", e.Task.Base, err)
	}
	files, err := unpack(data)
	if err != nil {
		return s, err
	}
	// Check the actual archive before any local compilation, including experiments.
	source, err := benchmarks.Files.ReadFile(id + "/source.sha256")
	if err != nil || strings.TrimSpace(string(source)) != fingerprint(files) {
		return s, errors.New("历史快照与内置源码摘要不符")
	}
	return Snapshot{e, files}, nil
}

func unpack(data []byte) (map[string][]byte, error) {
	r := tar.NewReader(bytes.NewReader(data))
	files := map[string][]byte{}
	for {
		h, err := r.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if h.Typeflag == tar.TypeDir || h.Typeflag == tar.TypeXGlobalHeader {
			continue
		}
		if h.Typeflag != tar.TypeReg || !fs.ValidPath(h.Name) || !filepath.IsLocal(h.Name) || strings.Contains(h.Name, "\\") || strings.Contains("/"+strings.ToLower(h.Name)+"/", "/.git/") {
			return nil, errors.New("快照包含特殊文件或非法路径")
		}
		b, err := io.ReadAll(r)
		if err != nil {
			return nil, err
		}
		files[h.Name] = b
	}
	if len(files) == 0 {
		return nil, errors.New("空快照")
	}
	return files, nil
}

// Materialize creates a new directory, never overwriting an existing one.
func (s Snapshot) Materialize(dir string) error {
	if err := os.Mkdir(dir, 0700); err != nil {
		return err
	}
	for file, b := range s.files {
		name := filepath.Join(dir, file)
		if err := os.MkdirAll(filepath.Dir(name), 0700); err != nil {
			return err
		}
		if err := os.WriteFile(name, b, 0600); err != nil {
			return err
		}
	}
	return nil
}

var errPatch = errors.New("补丁无法应用到指定起点")
var errProtected = errors.New("修改范围超出许可或包含特殊文件")

// Use Git's default path protections, then check every file before execution.
func (s Snapshot) apply(ctx context.Context, dir string, c Candidate) ([]string, error) {
	if len(c.patch) > 0 {
		cmd := git(ctx, dir, "apply", "--whitespace=nowarn", "-")
		cmd.Stdin = bytes.NewReader(c.patch)
		if err := cmd.Run(); err != nil {
			return nil, errPatch
		}
	}
	files, err := inventory(dir)
	if err != nil {
		return nil, err
	}
	var changed []string
	for file, b := range s.files {
		if files[file] != digest(b) {
			changed = append(changed, file)
		}
		delete(files, file)
	}
	for file := range files {
		changed = append(changed, file)
	}
	for _, file := range changed {
		if !slices.Contains(s.exercise.Task.Editable, file) {
			return nil, errProtected
		}
	}
	slices.Sort(changed)
	return changed, nil
}

func inventory(dir string) (map[string]string, error) {
	entries := map[string]string{}
	err := filepath.WalkDir(dir, func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if !d.Type().IsRegular() {
			return errProtected
		}
		rel, err := filepath.Rel(dir, name)
		if err != nil {
			return err
		}
		b, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		entries[filepath.ToSlash(rel)] = digest(b)
		return nil
	})
	return entries, err
}
