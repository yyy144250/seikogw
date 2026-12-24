package bench

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"path"
	"regexp"
	"strings"
)

// Task describes a reviewed Go exercise. Only Brief, Editable and the source
// snapshot are needed to prepare a candidate. No reference answer is required.
type Task struct {
	Version        int      `json:"version"`
	ID             string   `json:"id"`
	Revision       int      `json:"revision"`
	Brief          string   `json:"brief"`
	Base           string   `json:"base"`
	Sources        []string `json:"sources"`
	Editable       []string `json:"editable"`
	Protected      []string `json:"protected"`
	Environment    string   `json:"environment"`
	TimeoutSeconds int      `json:"timeoutSeconds"`
	Acceptance     Rules    `json:"acceptance"`
}
type Rules struct {
	Revision  int    `json:"revision"`
	Directory string `json:"directory"`
	Test      string `json:"test"`
}
type Exercise struct {
	Task       Task
	Suite      Suite
	Acceptance []byte
}

func decode(data []byte, dest any) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(dest); err != nil {
		return err
	}
	if d.Decode(new(any)) != io.EOF {
		return errors.New("清单包含额外内容")
	}
	return nil
}

var (
	identifier = regexp.MustCompile("^[a-z][a-z0-9-]*$")
	commit     = regexp.MustCompile("^[a-f0-9]{40}$")
	testName   = regexp.MustCompile("^Test[A-Za-z0-9_]+$")
	relative   = regexp.MustCompile("^[a-zA-Z0-9_][a-zA-Z0-9_./-]*$")
)

func safeRelative(name string) bool {
	return relative.MatchString(name) && fs.ValidPath(name) && !strings.Contains(name, "/.")
}
func Load(files fs.FS, id string) (Exercise, error) {
	var e Exercise
	if !identifier.MatchString(id) {
		return e, errors.New("无效任务 ID")
	}
	for name, dest := range map[string]any{"task.json": &e.Task, "suite.json": &e.Suite} {
		b, err := fs.ReadFile(files, id+"/"+name)
		if err != nil {
			return e, err
		}
		if err = decode(b, dest); err != nil {
			return e, err
		}
	}
	code, err := fs.ReadFile(files, id+"/acceptance.go.txt")
	if err != nil {
		return e, err
	}
	e.Acceptance = code
	t, a := e.Task, e.Task.Acceptance
	if t.ID != id || t.Version != 1 || t.Revision < 1 || !commit.MatchString(t.Base) || strings.TrimSpace(t.Brief) == "" || strings.TrimSpace(t.Environment) == "" || t.TimeoutSeconds < 1 || t.TimeoutSeconds > 600 || len(t.Sources) == 0 || len(t.Editable) == 0 || len(t.Protected) == 0 {
		return e, errors.New("任务格式、起点、范围或运行限制无效")
	}
	if a.Revision < 1 || !testName.MatchString(a.Test) || !safeRelative(a.Directory) || !strings.HasSuffix(e.Suite.Package, "/"+a.Directory) || len(bytes.TrimSpace(code)) == 0 {
		return e, errors.New("验收配置无效")
	}
	seen := map[string]bool{}
	for _, group := range [][]string{t.Protected, t.Editable} {
		for _, file := range group {
			if seen[file] || !safeRelative(file) {
				return e, errors.New("路径重复、越界或受保护")
			}
			seen[file] = true
		}
	}
	for _, file := range t.Editable {
		if path.Ext(file) != ".go" || strings.HasSuffix(file, "_test.go") {
			return e, errors.New("仅允许修改 Go 实现")
		}
	}
	for _, src := range t.Sources {
		if !safeRelative(src) {
			return e, errors.New("源路径无效")
		}
	}
	if _, err = e.Suite.selected(); err != nil {
		return e, err
	}
	for _, name := range e.Suite.Tests {
		if !strings.HasPrefix(name, a.Test+"/") {
			return e, errors.New("验收项超出指定测试")
		}
	}
	return e, nil
}
