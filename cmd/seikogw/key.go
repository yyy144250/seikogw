package main

// key.go 提供凭证的命令行管理。明文密钥只从标准输入读取，不出现在命令参数里。

import (
	"errors"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/yyy144250/seikogw/internal/store"
)

// 只接受管道或重定向，避免终端回显以及 shell 历史中的明文参数。
func readSecret(in io.Reader) (string, error) {
	if f, ok := in.(*os.File); ok {
		info, err := f.Stat()
		if err != nil || info.Mode()&os.ModeCharDevice != 0 {
			return "", errors.New("请通过管道输入密钥")
		}
	}
	data, err := io.ReadAll(io.LimitReader(in, 8193))
	value := strings.TrimSuffix(strings.TrimSuffix(string(data), "\n"), "\r")
	if err != nil || len(data) > 8192 || value == "" || strings.TrimSpace(value) != value || strings.ContainsAny(value, "\r\n\x00") {
		return "", errors.New("需要单行非空密钥，输入最多 8192 字节")
	}
	return value, nil
}

func keyCommand() *cobra.Command {
	p := &cobra.Command{Use: "key", Short: "管理供应商凭证"}
	for _, use := range []string{"list PROVIDER", "add-env PROVIDER NAME ENV", "add-stdin PROVIDER NAME", "enable PROVIDER KEY", "disable PROVIDER KEY"} {
		p.AddCommand(action(use, "使用供应商编号管理凭证，add-stdin 从管道写入本地 SQLite（明文）", cobra.ExactArgs(len(strings.Fields(use))-1), func(c *cobra.Command, db *store.Store, a []string) error {
			id, err := identifier(a[0])
			if err != nil {
				return err
			}
			ctx := c.Context()
			switch c.Name() {
			case "list":
				rows, err := db.Catalog(ctx)
				if err != nil {
					return err
				}
				for _, r := range rows {
					if r.ID == id {
						// 只显示管理所需字段，不打印引用和密钥值。
						for _, k := range r.Keys {
							c.Printf("%d\t%q\t%s\tenabled=%t\n", k.ID, k.Name, k.Source, k.Enabled)
						}
						return nil
					}
				}
				return store.ErrProviderNotFound
			case "add-env":
				return db.AddEnvKey(ctx, id, a[1], a[2])
			case "add-stdin":
				value, err := readSecret(c.InOrStdin())
				if err != nil {
					return err
				}
				return db.SaveLocalKey(id, 0, a[1], value)
			default:
				kid, err := identifier(a[1])
				if err != nil {
					return err
				}
				return db.SetKeyEnabled(ctx, id, kid, c.Name() == "enable")
			}
		}))
	}
	return p
}
