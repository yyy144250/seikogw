package main

// codex_app.go 预览并写入 Codex 桌面端配置，只改托管字段，发现冲突时拒绝覆盖。

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/pelletier/go-toml/v2"
	"github.com/pelletier/go-toml/v2/unstable"
	"github.com/yyy144250/seikogw/internal/agent"
	models "github.com/yyy144250/seikogw/internal/catalog"
	"github.com/yyy144250/seikogw/internal/distribution"
	"github.com/yyy144250/seikogw/internal/server"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type AppPreview struct {
	ExtrasUnavailable                         bool
	Login, Separate, InUse, Switched, Builtin bool
	IDs                                       []string
	OriginalModel, OriginalProvider           string
	Last                                      *server.CodexResult
	Path, Model, Address, Revision            string
	Connected, Conflict, Current              bool
}
type appBackup struct {
	BuiltinID      string   `json:",omitempty"`
	Login          bool     `json:",omitempty"`
	Separate       bool     `json:",omitempty"`
	IDs            []string `json:",omitempty"`
	CatalogHash    [32]byte
	Original       []byte
	Existed        bool
	Applied        [32]byte
	Model, Address string
	Override       string `json:",omitempty"`
}
type appFiles struct {
	path   string     // 配置文件路径
	backup string     // 备份文件路径
	data   []byte     // 当前配置内容
	exists bool       // 配置文件当前是否存在
	saved  *appBackup // 已保存的接入备份
}

func appRead(path string) ([]byte, bool, error) {
	info, e := os.Lstat(path)
	if os.IsNotExist(e) {
		return nil, false, nil
	}
	if e != nil {
		return nil, false, e
	}
	if !info.Mode().IsRegular() {
		return nil, false, errors.New("配置或备份不是普通文件，已停止")
	}
	b, e := os.ReadFile(path)
	return b, true, e
}

func codexPaths() (appFiles, error) {
	home := os.Getenv("CODEX_HOME")
	if home == "" {
		h, e := os.UserHomeDir()
		if e != nil {
			return appFiles{}, e
		}
		home = filepath.Join(h, ".codex")
	}
	if !filepath.IsAbs(home) {
		return appFiles{}, errors.New("CODEX_HOME 必须是绝对路径")
	}
	return appFiles{path: filepath.Join(home, "config.toml"), backup: filepath.Join(home, "seikogw-backup.json")}, nil
}

// 状态轮询只检查备份的文件类型。是否有效由接入页另行核对。
func codexBackupPresent() bool {
	if !canInspectCodex() {
		return false
	}
	f, err := codexPaths()
	if err != nil {
		return false
	}
	info, err := os.Lstat(f.backup)
	return err == nil && info.Mode().IsRegular()
}

func appLoad() (appFiles, error) {
	f, err := codexPaths()
	if err != nil {
		return f, err
	}
	b, ok, e := appRead(f.backup)
	if e != nil {
		return f, e
	}
	if ok {
		var a appBackup
		if json.Unmarshal(b, &a) != nil || (a.Model == "" && !a.Login) || (a.Login && a.Separate) || (a.BuiltinID != "" && (!a.Login || uuid.Validate(a.BuiltinID) != nil)) {
			return f, errors.New("备份异常，未修改配置")
		}
		f.saved = &a
	}
	f.data, f.exists, e = appRead(f.path)
	return f, e
}

// 供应商模式只追加本机供应商。接管模式还要替换顶层的默认模型和供应商。
func appConfig(src []byte, model, addr, token string, separate bool) ([]byte, error) {
	if !safeModel.MatchString(model) || strings.HasPrefix(model, "-") {
		return nil, errors.New("请选择有效模型")
	}
	var config map[string]any
	if toml.Unmarshal(src, &config) != nil {
		return nil, errors.New("原配置 TOML 无效")
	}
	if providers, ok := config["model_providers"].(map[string]any); ok && providers["seikogw"] != nil {
		return nil, errors.New("已有同名 seikogw 供应商，未覆盖")
	}
	if separate && config["model_provider"] == "seikogw" {
		return nil, errors.New("原配置已指定 seikogw，请先切回原供应商")
	}
	var result bytes.Buffer
	if separate {
		result.Write(src)
	} else {
		defaults, err := codexDefaults(src, map[string]string{"model": model, "model_provider": "seikogw"})
		if err != nil {
			return nil, err
		}
		result.Write(defaults)
	}
	fmt.Fprintf(&result, "\n[model_providers.seikogw]\nname = \"SeikoGW\"\nbase_url = \"http://%s/v1\"\nwire_api = \"responses\"\nexperimental_bearer_token = %q\n", addr, token)
	if separate {
		fmt.Fprintf(&result, "model_catalog_url = \"http://%s%s\"\n", addr, server.CodexCatalogPath)
	}
	var check map[string]any
	if toml.Unmarshal(result.Bytes(), &check) != nil || !separate && (check["model"] != model || check["model_provider"] != "seikogw") {
		return nil, errors.New("无法合并配置，未写入")
	}
	return result.Bytes(), nil
}

func codexDefaults(src []byte, pending map[string]string) ([]byte, error) {
	// 按 TOML 语法节点替换值，避免误改多行字符串或其他表里的同名字段。
	var p unstable.Parser
	p.Reset(src)
	var out bytes.Buffer
	pos := 0
	for p.NextExpression() {
		n := p.Expression()
		if n.Kind != unstable.KeyValue {
			break
		}
		k := n.Key()
		if !k.Next() {
			continue
		}
		name := string(k.Node().Data)
		v, ok := pending[name]
		if !ok || k.Next() {
			continue
		}
		raw := n.Value().Raw
		i, j := int(raw.Offset), int(raw.Offset+raw.Length)
		if i < pos || j <= i || j > len(src) {
			return nil, errors.New("模型字段格式不支持")
		}
		out.Write(src[pos:i])
		fmt.Fprintf(&out, "%q", v)
		pos = j
		delete(pending, name)
	}
	out.Write(src[pos:])
	var result bytes.Buffer
	for _, k := range []string{"model", "model_provider", "openai_base_url"} {
		if v, ok := pending[k]; ok {
			fmt.Fprintf(&result, "%s = %q\n", k, v)
		}
	}
	result.Write(out.Bytes())
	return result.Bytes(), nil
}

func appWrite(path string, data []byte, exclusive bool) error {
	dir := filepath.Dir(path)
	if e := os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	file, e := os.CreateTemp(dir, ".seiko-*")
	if e != nil {
		return e
	}
	defer os.Remove(file.Name())
	_, e = file.Write(data)
	if e == nil {
		e = file.Sync()
	}
	if ce := file.Close(); e == nil {
		e = ce
	}
	if e != nil {
		return e
	}
	if exclusive {
		return os.Link(file.Name(), path)
	}
	return os.Rename(file.Name(), path)
}
func (f appFiles) preview(addr, token string) AppPreview {
	b, _ := json.Marshal(f.saved)
	v := AppPreview{Path: f.path, Connected: f.saved != nil, Revision: fmt.Sprintf("%x:%t:%x", sha256.Sum256(f.data), f.exists, sha256.Sum256(b))}
	original := f.data
	if f.saved != nil {
		original = f.saved.Original
	}
	var fields struct {
		Model    string `toml:"model"`
		Provider string `toml:"model_provider"`
	}
	if toml.Unmarshal(original, &fields) == nil {
		v.OriginalModel = fields.Model
		v.OriginalProvider = fields.Provider
	}
	if a := f.saved; a != nil {
		v.IDs = a.IDs
		v.Separate = a.Separate
		v.Login = a.Login
		v.Builtin = a.BuiltinID != ""
		if a.Separate || a.Login {
			var current struct {
				Provider string `toml:"model_provider"`
				Model    string `toml:"model"`
			}
			if toml.Unmarshal(f.data, &current) == nil {
				v.InUse = a.Separate && (current.Provider == "seikogw" || (current.Model != v.OriginalModel && slices.Contains(a.IDs, current.Model)))
				v.Switched = a.Login && current.Provider != "seikogw"
			}
		}
		v.Model, v.Address = a.Model, a.Address
		if a.Override != "" {
			v.Model = a.Override
		}
		_, ok := f.restoreConfig()
		v.Conflict = !ok
		v.Current = !v.Conflict && addr == a.Address && token != "" && bytes.Contains(f.data, []byte(token))
	}
	return v
}

// CodexPreview 读取 Codex 桌面端当前配置，并报告能否安全接入。
func (d *Desktop) CodexPreview() (AppPreview, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	f, e := appLoad()
	if e != nil {
		return AppPreview{}, e
	}
	v := f.preview(d.address, d.codexBinding.Token())
	if v.Current {
		v.Last = d.codexBinding.Last()
		v.ExtrasUnavailable = v.Login && len(v.IDs) > 0 && !d.codexBinding.HasLoginExtras()
	}
	return v, nil
}
func (d *Desktop) SetCodexApp(model, revision string) error {
	return d.setApp(revision, appBackup{Model: model})
}
func (d *Desktop) SetCodexList(ids []string, revision string) error {
	if len(ids) == 0 || ids[0] == "" {
		return errors.New("请选择模型")
	}
	return d.setApp(revision, appBackup{Model: ids[0], IDs: ids})
}
func (d *Desktop) SetCodexProvider(ids []string, revision string) error {
	if len(ids) == 0 || ids[0] == "" {
		return errors.New("请选择模型")
	}
	return d.setApp(revision, appBackup{Model: ids[0], IDs: ids, Separate: true})
}
func (f appFiles) menuPath() string {
	return filepath.Join(filepath.Dir(f.path), "seikogw-models.json")
}
func (f appFiles) withMenu(data []byte, ids []string) []byte {
	if len(ids) == 0 {
		return data
	}
	return append([]byte(fmt.Sprintf("model_catalog_json = %q\n", f.menuPath())), data...)
}

// SetCodexLogin keeps the signed-in model as the default. Additional IDs are opt-in.
func (d *Desktop) SetCodexLogin(ids []string, revision string, builtin bool) error {
	a := appBackup{Login: true, IDs: ids}
	if builtin {
		a.BuiltinID = uuid.NewString()
	}
	return d.setApp(revision, a)
}

func (d *Desktop) setApp(revision string, a appBackup) error {
	model, ids := a.Model, a.IDs
	d.mu.Lock()
	defer d.mu.Unlock()
	f, e := appLoad()
	if e != nil {
		return e
	}
	v := f.preview(d.address, d.codexBinding.Token())
	if v.Revision != revision {
		return errors.New("配置已变化，请刷新预览")
	}
	if !a.Login && model == "" {
		a := f.saved
		if v.InUse {
			return errors.New("请先在 Codex 切回原供应商和模型，再断开")
		}
		if a == nil {
			return errors.New("没有接入备份")
		}
		if !bytes.Equal(f.data, a.Original) || f.exists != a.Existed {
			restored, ok := f.restoreConfig()
			if !ok {
				return errors.New("接入字段已变更或无法安全合并，请先对照 seikogw-backup.json 合并，未覆盖")
			}
			latest, err := appLoad()
			if err != nil {
				return err
			}
			if latest.preview(d.address, d.codexBinding.Token()).Revision != revision {
				return errors.New("还原期间配置发生变化，已保留修改")
			}
			if a.Existed || len(restored) > 0 {
				e = appWrite(f.path, restored, false)
			} else {
				e = os.Remove(f.path)
			}
			if e != nil {
				return e
			}
		}
		d.codexBinding.Bind("", "")
		if !a.Separate && !a.Login && len(a.IDs) > 0 {
			if raw, ok, err := appRead(f.menuPath()); err == nil && ok && sha256.Sum256(raw) == a.CatalogHash {
				if err = os.Remove(f.menuPath()); err != nil {
					return err
				}
			}
		}
		return os.Remove(f.backup)
	}
	if v.Connected {
		return errors.New("请先断开原接入")
	}
	if d.srv == nil || d.active == 0 && !a.Login || d.token == "" || d.model != "" && model != d.model {
		return errors.New("请检查网关状态和限定模型")
	}
	token := uuid.NewString()
	a.Original, a.Existed, a.Address = f.data, f.exists, d.address
	if a.Login && d.route != unifiedRoute {
		return errors.New("原生融合需要统一网关")
	}
	data, e := a.render(token)
	if e != nil {
		return e
	}
	var digest [32]byte
	var raw []byte
	if len(ids) > 0 {
		if d.route != unifiedRoute {
			return errors.New("多模型需要统一网关")
		}
		var original map[string]any
		if toml.Unmarshal(f.data, &original) != nil || original["model_catalog_json"] != nil {
			return errors.New("已有自定义目录，未覆盖")
		}
		raw, e = d.codexCatalog(ids)
		if e != nil {
			return e
		}
	}
	if len(ids) > 0 && !a.Separate && !a.Login {
		var err error
		if err = appWrite(f.menuPath(), raw, true); err != nil {
			return err
		}
		digest = sha256.Sum256(raw)
		data = f.withMenu(data, ids)
		defer func() {
			if d.codexBinding.Token() != token {
				if buf, ok, _ := appRead(f.menuPath()); ok && sha256.Sum256(buf) == digest {
					os.Remove(f.menuPath())
				}
			}
		}()
	}
	a.CatalogHash, a.Applied = digest, sha256.Sum256(data)
	b, e := json.Marshal(a)
	if e != nil {
		return e
	}
	if e = appWrite(f.backup, b, true); e != nil {
		return e
	}
	now, exists, e := appRead(f.path)
	if e != nil || exists != f.exists || !bytes.Equal(now, f.data) {
		return errors.New("配置已变化，保留备份，未覆盖")
	}
	if e = appWrite(f.path, data, !f.exists); e != nil {
		return e
	}
	if a.Login {
		d.codexBinding.BindLogin(token, a.BuiltinID, ids, raw)
	} else if a.Separate {
		d.codexBinding.BindCatalog(token, ids, raw)
	} else {
		d.codexBinding.BindList(token, model, ids)
	}
	return nil
}

// RebindCodex 只改网关绑定。保留首次写入的模型和摘要，供断开时三方合并。
func (d *Desktop) RebindCodex(model, revision string, route, account int64) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	f, err := appLoad()
	if err != nil {
		return err
	}
	v := f.preview(d.address, d.codexBinding.Token())
	if !v.Connected || v.Conflict || v.Revision != revision {
		return errors.New("配置已变化，请重新检查接入")
	}
	if d.srv == nil || d.active == 0 && !v.Login || d.token == "" || d.route != route || d.account != account || d.model != "" && d.model != model {
		return errors.New("网关或账号已变化，请重新选择模型")
	}
	if d.address != v.Address {
		return errors.New("端口已变化，请恢复原端口或断开后重新接入")
	}
	token, err := f.bindingToken()
	if err != nil {
		return errors.New("无法读取 Codex 配置")
	}
	if _, err = uuid.Parse(token); err != nil || token == d.token {
		return errors.New("无效的接入令牌")
	}
	if v.Login {
		if d.route != unifiedRoute || model != "" {
			return errors.New("请使用统一网关，在 Codex 内切换模型")
		}
		raw, err := d.codexCatalog(v.IDs)
		if err != nil {
			return err
		}
		d.codexBinding.BindLogin(token, f.saved.BuiltinID, v.IDs, raw)
		return nil
	}
	if !safeModel.MatchString(model) || strings.HasPrefix(model, "-") {
		return errors.New("请选择有效模型")
	}
	if len(v.IDs) > 0 && (d.route != unifiedRoute || model != v.Model) {
		return errors.New("请使用统一网关并在 Codex 菜单切换模型")
	}
	if model != v.Model {
		a := *f.saved
		a.Override = model
		data, err := json.Marshal(a)
		if err != nil {
			return err
		}
		latest, err := appLoad()
		if err != nil {
			return err
		}
		if latest.preview(d.address, token).Revision != revision {
			return errors.New("配置已变化，请重新选择模型")
		}
		if err = appWrite(f.backup, data, false); err != nil {
			return err
		}
	}
	if v.Separate {
		raw, err := d.codexCatalog(v.IDs)
		if err != nil {
			return err
		}
		d.codexBinding.BindCatalog(token, v.IDs, raw)
	} else {
		d.codexBinding.BindList(token, model, v.IDs)
	}
	return nil
}

func (d *Desktop) codexCatalog(ids []string) ([]byte, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	idx, ms, _, err := d.directory()
	if err != nil {
		return nil, err
	}
	var visible []models.Model
	for _, m := range ms {
		if !idx.Hidden[m.ID] {
			visible = append(visible, m)
		}
	}
	chosen, err := distribution.Select(agent.Spec{Protocol: "responses", Multiple: true}, visible, ids)
	if err != nil {
		return nil, err
	}
	entries := []map[string]any{}
	for n, m := range chosen {
		window := m.Context
		if window == 0 {
			window = 8192
		}
		entry := catalogEntry(m.ID, window)
		entry["display_name"] = m.Name + " · " + m.Source.Label
		entry["priority"] = n + 1
		entries = append(entries, entry)
	}
	return json.Marshal(map[string]any{"models": entries})
}

// Render deterministically so restoration can verify the initial file even
// after Codex saves a different model. No Codex login data is read here.
func (a appBackup) render(token string) ([]byte, error) {
	if !a.Login {
		return appConfig(a.Original, a.Model, a.Address, token, a.Separate)
	}
	var config map[string]any
	if toml.Unmarshal(a.Original, &config) != nil {
		return nil, errors.New("原配置 TOML 无效")
	}
	providers, _ := config["model_providers"].(map[string]any)
	if providers["seikogw"] != nil || config["model_provider"] == "seikogw" || config["model_catalog_json"] != nil || config["openai_base_url"] != nil {
		return nil, errors.New("已有网关或自定义目录，请先断开原接入。未覆盖配置")
	}
	fields := map[string]string{"model_provider": "seikogw"}
	if a.BuiltinID != "" {
		fields["openai_base_url"] = "http://" + a.Address + server.CodexBuiltinPath + a.BuiltinID
	}
	defaults, err := codexDefaults(a.Original, fields)
	if err != nil {
		return nil, err
	}
	var result bytes.Buffer
	result.Write(defaults)
	base := "http://" + a.Address + server.CodexLoginPath
	fmt.Fprintf(&result, `
[model_providers.seikogw]
name = "SeikoGW"
base_url = %q
model_catalog_url = %q
wire_api = "responses"
requires_openai_auth = true
supports_websockets = false
[model_providers.seikogw.http_headers]
%q = %q
`, base, base+"/models", server.CodexLoginHeader, token)
	var check map[string]any
	if toml.Unmarshal(result.Bytes(), &check) != nil || check["model_provider"] != "seikogw" {
		return nil, errors.New("无法合并 Codex 配置")
	}
	return result.Bytes(), nil
}
