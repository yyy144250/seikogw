package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"github.com/yyy144250/seikogw/internal/credential"
	"github.com/yyy144250/seikogw/internal/server"
)

// 发布构建可通过 -ldflags "-X main.version=..." 指定版本。
var version = "dev"

func main() {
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
	root.AddCommand(providerCommand(), keyCommand(credential.Keychain{}), modelsCommand())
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
	srv := &http.Server{Addr: cfg.Listen, Handler: server.New(cfg), ReadHeaderTimeout: 10 * time.Second}
	// 缓冲一个结果，收到退出信号后监听协程也能独立结束。
	done := make(chan error, 1)
	go func() {
		log.Printf("seikogw listening on %s", cfg.Listen)
		done <- srv.ListenAndServe()
	}()
	select {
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
