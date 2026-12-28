//go:build desktop && darwin

package main

// desktop_main.go 启动 macOS 桌面窗口，绑定 Desktop 方法，并嵌入前端资源。

import (
	"context"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"github.com/yyy144250/seikogw/frontend"
	"github.com/yyy144250/seikogw/internal/extensions"
	"github.com/yyy144250/seikogw/internal/plan"
)

func (*Desktop) OpenHealthOnLaunch() bool { return slices.Contains(os.Args[1:], "--health") }

func main() {
	// Run the stdio proxy before initializing Wails or reading user settings.
	if len(os.Args) > 1 && os.Args[1] == "mcp" {
		cliMain()
		return
	}
	assets, err := fs.Sub(frontend.Assets, "dist")
	if err != nil {
		log.Fatal(err)
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	app := &Desktop{plans: &plan.Store{Path: filepath.Join(dir, "SeikoGW", "plans.json")}}
	app.ext.registry, err = extensions.OpenWithBuiltins(filepath.Join(dir, "SeikoGW", "extensions-v1.json"), frontend.BuiltinExtensions)
	if err != nil {
		log.Print("无法读取本机扩展列表")
	}
	app.bench.dir = filepath.Join(dir, "SeikoGW", "bench", "v1")
	menuCtx, stopMenu := context.WithCancel(context.Background())
	defer stopMenu()
	err = wails.Run(&options.App{
		Title: "SeikoGW", Width: 1140, Height: 780, MinWidth: 900, MinHeight: 640,
		Mac:         &mac.Options{TitleBar: mac.TitleBarHiddenInset(), Appearance: mac.NSAppearanceNameAqua},
		AssetServer: &assetserver.Options{Assets: assets},
		Bind:        []interface{}{app},
		OnStartup: func(ctx context.Context) {
			app.traces.copyKey = func(token string) error { return runtime.ClipboardSetText(ctx, token) }
			if err := app.restoreLinks(); err != nil {
				log.Print("部分设备连接未恢复：", err)
			}
			if err := app.resumeService(); err != nil {
				log.Print("未恢复统一网关：", err)
			}
			if err := app.restoreSharing(); err != nil {
				log.Print("未恢复共享：", err)
			}
			go app.backfill(ctx)
			app.browser = func(link string) error { runtime.BrowserOpenURL(ctx, link); return nil }
			app.chooseRollout = func() ([]string, error) {
				home, _ := os.UserHomeDir()
				return runtime.OpenMultipleFilesDialog(ctx, runtime.OpenDialogOptions{Title: "选择 Codex 会话（可多选），仅分析本次快照", DefaultDirectory: filepath.Join(home, ".codex", "sessions"), Filters: []runtime.FileFilter{{DisplayName: "Codex JSONL", Pattern: "*.jsonl"}}})
			}
			app.ext.choose = func() (string, error) {
				return runtime.OpenDirectoryDialog(ctx, runtime.OpenDialogOptions{Title: "选择已审阅的扩展根目录"})
			}
			app.chooseWork = func() (string, error) {
				return runtime.OpenDirectoryDialog(ctx, runtime.OpenDialogOptions{Title: "选择工作目录并打开终端"})
			}
			app.bench.save = func(name string) (string, error) {
				return runtime.SaveFileDialog(ctx, runtime.SaveDialogOptions{Title: "导出实验报告", DefaultFilename: name, Filters: []runtime.FileFilter{{DisplayName: "JSON", Pattern: "*.json"}}})
			}
			app.chooseProject = func() (string, error) {
				return runtime.OpenDirectoryDialog(ctx, runtime.OpenDialogOptions{Title: "选择项目目录，关联此任务的全部请求"})
			}
			app.chooseRepo = func() (string, error) {
				return runtime.OpenDirectoryDialog(ctx, runtime.OpenDialogOptions{Title: "选择本地 Git 仓库根目录"})
			}
		},
		OnDomReady: func(ctx context.Context) { app.tray(ctx, menuCtx) }, HideWindowOnClose: true,
		OnShutdown: func(context.Context) {
			stopMenu()
			app.traces.shutdown()
			app.agent.shutdown()
			app.ext.shutdown()
			app.analysis.shutdown()
			app.bench.shutdown()
			if err := app.suspendSharing(); err != nil {
				log.Print("未保存共享：", err)
			}
			app.Stop()
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}
