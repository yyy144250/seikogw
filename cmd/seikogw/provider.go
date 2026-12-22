package main

// provider.go 提供供应商的命令行增删改查。帮助和参数校验发生在打开数据库之前。

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/yyy144250/seikogw/internal/config"
	"github.com/yyy144250/seikogw/internal/store"
)

// 先由 Cobra 校验参数数量，再开库，确保 help 不触发迁移。
type operation func(*cobra.Command, *store.Store, []string) error

func action(use, short string, args cobra.PositionalArgs, fn operation) *cobra.Command {
	return &cobra.Command{Use: use, Short: short, Args: args, RunE: func(c *cobra.Command, a []string) error {
		db, err := openStore()
		if err != nil {
			return err
		}
		defer db.Close()
		return fn(c, db, a)
	}}
}

func identifier(s string) (int64, error) {
	id, err := strconv.ParseInt(s, 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("ID 必须是正整数")
	}
	return id, nil
}

func providerCommand() *cobra.Command {
	p := &cobra.Command{Use: "provider", Short: "管理本地供应商"}
	p.AddCommand(action("add NAME URL [KEY_ENV]", "添加服务商，可指定环境变量名", cobra.RangeArgs(2, 3), func(c *cobra.Command, db *store.Store, a []string) error {
		v := config.Provider{Name: a[0], URL: a[1]}
		if len(a) == 3 {
			v.KeyEnv = a[2]
		}
		return db.AddProvider(c.Context(), v)
	}), action("list", "查看编号、名称、开关和凭证数量", cobra.NoArgs, func(c *cobra.Command, db *store.Store, _ []string) error {
		rows, err := db.Catalog(c.Context())
		if err != nil {
			return err
		}
		for _, r := range rows {
			c.Printf("%d\t%q\tenabled=%t\tkeys=%d\n", r.ID, r.Name, r.Enabled, len(r.Keys))
		}
		return nil
	}))
	for _, use := range []string{"rename ID NAME", "enable ID", "disable ID"} {
		p.AddCommand(action(use, "按编号改名或启停", cobra.ExactArgs(len(strings.Fields(use))-1), func(c *cobra.Command, db *store.Store, a []string) error {
			id, err := identifier(a[0])
			if err != nil {
				return err
			}
			if c.Name() == "rename" {
				return db.RenameProvider(c.Context(), id, a[1])
			}
			return db.SetProviderEnabled(c.Context(), id, c.Name() == "enable")
		}))
	}
	return p
}
