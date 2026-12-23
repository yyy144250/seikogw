package main

// native_codex.go 用 Codex 自己的 ChatGPT 登录启动原生会话，流量不经过本地网关。

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"github.com/yyy144250/seikogw/internal/codexaccount"
)

func nativeCommand(s codexaccount.Snapshot, model, binary, home string, config []byte) (string, error) {
	if s.Identity == nil || s.Identity.Type != "chatgpt" {
		return "", errors.New("请先在 Codex 使用 ChatGPT 登录")
	}
	if !safeModel.MatchString(model) || strings.HasPrefix(model, "-") {
		return "", errors.New("无效模型")
	}
	found := false
	for _, m := range s.Models {
		if m.Model == model {
			found = true
			break
		}
	}
	if !found {
		return "", errors.New("当前账号未列出此模型，请刷新账号")
	}
	var cfg map[string]any
	if toml.Unmarshal(config, &cfg) != nil {
		return "", errors.New("无法检查 Codex 配置")
	}
	providers, _ := cfg["model_providers"].(map[string]any)
	if cfg["openai_base_url"] != nil || cfg["chatgpt_base_url"] != nil || providers["openai"] != nil || cfg["profile"] != nil || cfg["forced_login_method"] != nil && cfg["forced_login_method"] != "chatgpt" {
		return "", errors.New("检测到自定义端点、配置档或登录限制，请在 Codex 内核对后启动")
	}
	return "env -u OPENAI_API_KEY -u CODEX_API_KEY -u OPENAI_BASE_URL -u OPENAI_AUTH_TOKEN CODEX_HOME=" + quote(home) + " " + quote(binary) + ` -c 'model_provider="openai"' -c 'forced_login_method="chatgpt"' -m ` + quote(model), nil
}

// Each new terminal receives only the native model choice, never a gateway token.
func (d *Desktop) OpenNativeCodex(model string) (bool, error) {
	if d.chooseWork == nil {
		return false, errors.New("请使用 macOS 桌面应用")
	}
	dir, err := d.chooseWork()
	if err != nil || dir == "" {
		return false, err
	}
	f, err := appLoad()
	if err != nil {
		return false, err
	}
	path, err := codexaccount.Binary()
	if err != nil {
		return false, err
	}
	s, err := codexaccount.Read()
	if err != nil {
		return false, err
	}
	command, err := nativeCommand(s, model, path, filepath.Dir(f.path), f.data)
	if err != nil {
		return false, err
	}
	if _, err = os.Stat(dir); err != nil {
		return false, errors.New("项目目录不可用")
	}
	if exec.Command("/usr/bin/osascript", "-e", `on run argv
 tell application "Terminal"
 do script ("cd -- " & quoted form of (item 1 of argv) & " && " & (item 2 of argv))
 activate
 end tell
end run`, dir, command).Run() != nil {
		return false, errors.New("请检查终端自动化权限")
	}
	return true, nil
}
