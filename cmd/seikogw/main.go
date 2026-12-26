// Package main 提供 SeikoGW 的命令行网关和 macOS 桌面入口。
package main

// main.go 解析命令行、启动网关进程，并在 SIGHUP 时重载上游池。

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"github.com/yyy144250/seikogw/internal/agentmcp"
	"github.com/yyy144250/seikogw/internal/server"
)

// 发布构建可通过 -ldflags "-X main.version=..." 指定版本。
var version = "dev"

func cliMain() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := newRootCommand(runGateway).ExecuteContext(ctx); err != nil {
		log.Fatal(err)
	}
}

// start 是传入的函数。测试可以替换它，避免真的打开数据库和端口。
func newRootCommand(start func(context.Context) error) *cobra.Command {
	run := func(cmd *cobra.Command, _ []string) error { return start(cmd.Context()) }
	root := &cobra.Command{Use: "seikogw", Short: "SeikoGW 个人 AI 网关", Version: version,
		Args: cobra.NoArgs, RunE: run, SilenceErrors: true, SilenceUsage: true}
	root.CompletionOptions.DisableDefaultCmd = true
	root.AddCommand(providerCommand(), keyCommand(), modelsCommand())
	root.AddCommand(&cobra.Command{Use: "mcp", Short: "连接已授权的本机桌面应用，提供只读 MCP 标准输入输出", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := agentmcp.Run(cmd.Context()); err != nil {
				return errors.New("MCP 连接已关闭或不可用，请检查 SeikoGW 的 Agent 数据设置并重新连接")
			}
			return nil
		}})
	root.AddCommand(&cobra.Command{Use: "start", Short: "启动本地网关", Args: cobra.NoArgs, RunE: run},
		&cobra.Command{Use: "version", Short: "显示版本", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := fmt.Fprintln(cmd.OutOrStdout(), version)
			return err
		}})
	return root
}

// 只有启动命令进入这里，帮助和版本查询不读取个人配置。
func runGateway(ctx context.Context) error {
	cfg, err := loadConfig(ctx)
	if err != nil {
		return fmt.Errorf("load gateway configuration: %w", err)
	}
	// HUP 只刷新 SQLite 中的供应商配置。另一个终端的环境变量无法传给本进程。
	hup := make(chan os.Signal, 1)
	signal.Notify(hup, syscall.SIGHUP)
	defer signal.Stop(hup)
	db, e := openStore()
	if e != nil {
		return e
	}
	journal := db.Journal()
	defer journal.Close()
	handler, replace, _ := server.NewTracked(cfg, journal)
	srv := &http.Server{Addr: cfg.Listen, Handler: handler, ReadHeaderTimeout: 10 * time.Second}
	// 缓冲一个结果，收到退出信号后监听协程也能独立结束。
	done := make(chan error, 1)
	go func() {
		log.Printf("seikogw listening on %s pid=%d", cfg.Listen, os.Getpid())
		done <- srv.ListenAndServe()
	}()
	for {
		select {
		case <-hup:
			next, err := loadConfig(ctx)
			if err != nil {
				log.Printf("reload failed, keeping previous routes: %v", err)
				continue
			}
			replace(next)
			log.Print("provider routes reloaded")
		case err := <-done:
			if errors.Is(err, http.ErrServerClosed) {
				return nil
			}
			return err
		case <-ctx.Done():
			// 原上下文已取消，给正在处理的请求独立的退出时间。
			shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			return srv.Shutdown(shutdown)
		}
	}
}
