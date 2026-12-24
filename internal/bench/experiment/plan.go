// Package experiment plans paired trials. Agent and route are fixed across
// a pair. Only the requested generation effort varies.
package experiment

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"

	"github.com/yyy144250/seikogw/benchmarks"
	"github.com/yyy144250/seikogw/internal/bench"
)

type Config struct {
	Version        int      `json:"version"`
	Mode           string   `json:"mode"`
	Agent          string   `json:"agent"`
	AgentVersion   string   `json:"agentVersion"`
	Model          string   `json:"model"`
	Route          string   `json:"route"`
	Tasks          []string `json:"tasks"`
	Efforts        []string `json:"efforts"`
	Repeats        int      `json:"repeats"`
	Order          string   `json:"order"`
	RequestLimit   int      `json:"requestLimit"`
	TimeoutSeconds int      `json:"timeoutSeconds"`
	Parallel       int      `json:"parallel"`
}

type Trial struct {
	ID       string `json:"id"`
	Task     string `json:"task"`
	Revision int    `json:"revision"`
	Base     string `json:"base"`
	Repeat   int    `json:"repeat"`
	Effort   string `json:"effort"`
}

type Plan struct {
	ID            string  `json:"id"`
	Config        Config  `json:"config"`
	Variable      string  `json:"variable"`
	RequestBudget int     `json:"requestBudget"`
	Trials        []Trial `json:"trials"`
}

func Parse(r io.Reader) (Plan, error) {
	var c Config
	d := json.NewDecoder(r)
	d.DisallowUnknownFields()
	if err := d.Decode(&c); err != nil {
		return Plan{}, err
	}
	if d.Decode(new(any)) != io.EOF {
		return Plan{}, errors.New("实验定义包含多余内容")
	}
	return Build(c, rand.Text())
}

var label = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}$")

func Build(c Config, id string) (Plan, error) {
	var p Plan
	if !label.MatchString(id) || c.Version != 1 || !label.MatchString(c.Model) || !label.MatchString(c.AgentVersion) || c.Route != "local-fixture" {
		return p, errors.New("需要有效的实验 ID、模型、版本和本地模拟线路")
	}
	switch c.Mode {
	case "mock", "loopback", "synthetic":
		if c.Agent != "mock" || c.AgentVersion != "1" {
			return p, errors.New("模拟执行器版本不匹配")
		}
	case "codex-loopback":
		if c.Agent != "codex" {
			return p, errors.New("需要 Codex CLI")
		}
	default:
		return p, errors.New("不支持该模式，禁止外部模型调用")
	}
	if !slices.Equal(c.Efforts, []string{"medium", "high"}) || c.Order != "alternate" && c.Order != "fixed" {
		return p, errors.New("仅支持 medium、high 配对，顺序为 fixed 或 alternate")
	}
	if c.Repeats < 1 || c.Repeats > 20 || c.Parallel < 1 || c.Parallel > 4 || c.RequestLimit < 1 || c.RequestLimit > 100 || c.TimeoutSeconds < 1 || c.TimeoutSeconds > 600 || len(c.Tasks) == 0 || len(c.Tasks) > 16 || len(c.Tasks)*c.Repeats*2 > 100 {
		return p, errors.New("实验为空或超出执行限制")
	}
	p = Plan{ID: id, Config: c, Variable: "reasoning_effort"}
	seen := map[string]bool{}
	for _, task := range c.Tasks {
		if seen[task] {
			return Plan{}, errors.New("任务重复，请使用 repeats")
		}
		seen[task] = true
		e, err := bench.Load(benchmarks.Files, task)
		if err != nil {
			return Plan{}, err
		}
		for i := 0; i < c.Repeats; i++ {
			for j := 0; j < 2; j++ {
				order := j
				if c.Order == "alternate" {
					order = (i + j) % 2
				}
				p.Trials = append(p.Trials, Trial{ID: fmt.Sprintf("%s-%03d", id, len(p.Trials)+1), Task: task, Revision: e.Task.Revision, Base: e.Task.Base, Repeat: i + 1, Effort: c.Efforts[order]})
			}
		}
	}
	p.RequestBudget = len(p.Trials) * c.RequestLimit
	return p, nil
}

func (p Plan) Validate() error {
	want, err := Build(p.Config, p.ID)
	if err != nil {
		return err
	}
	if p.Variable != want.Variable || p.RequestBudget != want.RequestBudget || !slices.Equal(p.Trials, want.Trials) {
		return errors.New("实验计划与任务或预算不符")
	}
	return nil
}
