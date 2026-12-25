// Package extensions 在宿主内识别用户选择的本地开发扩展。这里只解析清单和资源，
// 不执行扩展代码，也不授予任何 Wails、账号、文件或网络能力。
package extensions

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/mod/semver"
)

const (
	ManifestFile = "seikogw.extension.json"
	APIVersion   = 1
	// HostVersion 是宿主提供的扩展兼容版本，和按提交生成的开发包名称分开。
	HostVersion     = "0.1.0"
	UsageSummary    = "usage:read-summary"
	UsageCost       = "usage:read-cost"
	RequestSelected = "request:read-selected"
)

type Manifest struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Version     string        `json:"version"`
	APIVersion  int           `json:"apiVersion"`
	Description string        `json:"description"`
	Author      string        `json:"author"`
	Engines     Engines       `json:"engines"`
	Permissions []string      `json:"permissions"`
	Contributes Contributions `json:"contributes"`
}

type Engines struct {
	SeikoGW string `json:"seikogw,omitempty"`
}

type Contributions struct {
	Pages    []Page    `json:"pages"`
	Commands []Command `json:"commands"`
	Actions  []Action  `json:"actions"`
}

type Page struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Entry string `json:"entry"`
}

type Command struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Page  string `json:"page"`
}

type Action struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Location string `json:"location"`
	Template string `json:"template"`
}

var (
	idPattern       = regexp.MustCompile(`^[a-z][a-z0-9-]*(\.[a-z0-9][a-z0-9-]*)*$`)
	pagePattern     = regexp.MustCompile(`^dist/[a-zA-Z0-9_-]+\.html$`)
	templatePattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+\.(md|txt)$`)
	ErrIncompatible = errors.New("扩展需要其他 API 或宿主版本")
	errManifest     = errors.New("扩展清单无效，请检查必填项、格式和重复字段")
	errPermission   = errors.New("扩展权限未知、重复或与功能不匹配")
)

func validID(s string) bool { return len(s) <= 64 && idPattern.MatchString(s) }
func label(s string, max int) bool {
	return s != "" && strings.TrimSpace(s) == s && utf8.RuneCountInString(s) <= max &&
		strings.IndexFunc(s, func(r rune) bool { return !unicode.IsPrint(r) }) < 0
}

func version(s string) bool {
	return len(s) <= 64 && strings.Count(strings.SplitN(strings.SplitN(s, "+", 2)[0], "-", 2)[0], ".") == 2 && semver.IsValid("v"+s)
}

func (m Manifest) validate() error {
	if !validID(m.ID) || !label(m.Name, 64) || !version(m.Version) || !label(m.Author, 96) || !label(m.Description, 320) || m.APIVersion < 1 {
		return errManifest
	}
	if v := m.Engines.SeikoGW; v != "" {
		min, ok := strings.CutPrefix(v, ">=")
		if !ok || !version(min) {
			return errManifest
		}
		if semver.Compare("v"+HostVersion, "v"+min) < 0 {
			return ErrIncompatible
		}
	}
	if m.APIVersion != APIVersion {
		return ErrIncompatible
	}
	c := m.Contributes
	if len(c.Pages)+len(c.Actions) == 0 || len(c.Pages) > 4 || len(c.Commands) > 16 || len(c.Actions) > 8 {
		return errors.New("扩展需提供页面或请求操作，最多 4 个页面、16 条命令和 8 个操作")
	}
	requested := map[string]bool{}
	for _, p := range m.Permissions {
		if requested[p] || p != UsageSummary && p != UsageCost && p != RequestSelected {
			return errPermission
		}
		requested[p] = true
	}
	if requested[UsageCost] && !requested[UsageSummary] || requested[UsageSummary] && len(c.Pages) == 0 || requested[RequestSelected] != (len(c.Actions) > 0) {
		return errPermission
	}
	// 每种贡献点在自己的命名空间内唯一，命令只能跳转到此扩展声明的页面。
	pages, commands, actions := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, p := range c.Pages {
		if !validID(p.ID) || pages[p.ID] || !label(p.Title, 64) || !pagePattern.MatchString(p.Entry) {
			return errors.New("页面 ID 重复、标题无效或入口不在 dist 目录")
		}
		pages[p.ID] = true
	}
	for _, cmd := range c.Commands {
		if !validID(cmd.ID) || commands[cmd.ID] || !label(cmd.Title, 64) || !pages[cmd.Page] {
			return errors.New("命令 ID 重复、标题无效或引用了不存在的页面")
		}
		commands[cmd.ID] = true
	}
	for _, a := range c.Actions {
		if !validID(a.ID) || actions[a.ID] || !label(a.Title, 64) || a.Location != "request.detail" || !templatePattern.MatchString(a.Template) {
			return errors.New("请求操作无效，请检查 ID、位置和根目录模板")
		}
		actions[a.ID] = true
	}
	return nil
}

// encoding/json 默认合并重复键，且允许大小写不同的键写入同一字段。
// 清单要与展示和权限检查共用唯一解释，先检查结构，再严格解码。
func parseManifest(data []byte) (Manifest, error) {
	var m Manifest
	d := json.NewDecoder(bytes.NewReader(data))
	if !utf8.Valid(data) || !unique(d, 0) {
		return m, errManifest
	}
	if _, err := d.Token(); err != io.EOF {
		return m, errManifest
	}
	d = json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if d.Decode(&m) != nil {
		return m, errManifest
	}
	return m, m.validate()
}

func unique(d *json.Decoder, depth int) bool {
	if depth > 8 {
		return false
	}
	v, err := d.Token()
	if err != nil || v == nil {
		return false
	}
	switch v {
	case json.Delim('{'):
		keys := map[string]bool{}
		for d.More() {
			k, err := d.Token()
			key, ok := k.(string)
			name := strings.ToLower(key)
			if err != nil || !ok || !label(key, 32) || !ascii(key) || keys[name] || !unique(d, depth+1) {
				return false
			}
			keys[name] = true
		}
	case json.Delim('['):
		for d.More() {
			if !unique(d, depth+1) {
				return false
			}
		}
	default:
		return true
	}
	_, err = d.Token()
	return err == nil
}

func ascii(s string) bool { return len(s) == utf8.RuneCountInString(s) }
