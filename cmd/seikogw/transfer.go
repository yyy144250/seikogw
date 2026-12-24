package main

import (
	"encoding/json"
	"errors"
	"github.com/yyy144250/seikogw/internal/store"
	"strings"
)

type AccountBundle struct {
	Version   int
	Providers []store.AccountConfig
	ChatGPT   int
}

func (d *Desktop) ExportAccounts() (string, error) {
	db, e := openStore()
	if e != nil {
		return "", e
	}
	defer db.Close()
	p, e := db.AccountConfigs()
	if e != nil {
		return "", e
	}
	v := AccountBundle{Version: 1, Providers: p}
	if d.plans != nil {
		a, e := d.plans.Accounts()
		if e != nil {
			return "", e
		}
		v.ChatGPT = len(a)
	}
	b, e := json.MarshalIndent(v, "", "  ")
	return string(b), e
}
func (d *Desktop) ImportAccounts(raw string, apply bool) (AccountBundle, error) {
	var v AccountBundle
	r := json.NewDecoder(strings.NewReader(raw))
	r.DisallowUnknownFields()
	if len(raw) > 1<<20 || !json.Valid([]byte(raw)) || r.Decode(&v) != nil || v.Version != 1 || v.Providers == nil || v.ChatGPT < 0 {
		return AccountBundle{}, errors.New("请粘贴 SeikoGW 账号配置，限 1 MiB")
	}
	db, e := openStore()
	if e != nil {
		return v, e
	}
	defer db.Close()
	if err := db.PreviewConfigs(v.Providers); err != nil || !apply {
		return v, err
	}
	return v, db.ImportConfigs(v.Providers)
}
