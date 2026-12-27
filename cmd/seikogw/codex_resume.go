package main

import (
	"crypto/sha256"
	"net/netip"
	"os"

	"github.com/google/uuid"
	"github.com/pelletier/go-toml/v2"
	"github.com/yyy144250/seikogw/internal/server"
)

// Only a matching managed Codex login can restore an official endpoint.
// Other Codex modes need a user-selected source and stay manual.
type savedLogin struct {
	port      int
	token     string
	builtinID string
	ids       []string
}

// An isolated database must not implicitly inspect or attach the default Codex.
func canInspectCodex() bool {
	return os.Getenv("SEIKOGW_DB_PATH") == "" || os.Getenv("CODEX_HOME") != ""
}

func savedCodexLogin() *savedLogin {
	if !canInspectCodex() {
		return nil
	}
	f, err := appLoad()
	if err != nil || f.saved == nil || !f.saved.Login || !f.exists {
		return nil
	}
	a := f.saved
	address, err := netip.ParseAddrPort(a.Address)
	if err != nil || address.Addr().String() != "127.0.0.1" || address.Port() < 1024 || address.String() != a.Address {
		return nil
	}
	if _, ok := f.restoreConfig(); !ok {
		return nil
	}
	token, err := f.bindingToken()
	if err != nil || uuid.Validate(token) != nil {
		return nil
	}
	// Even the exact-file fast path must bind the ID and address to the
	// applied configuration, not just trust the fields in the backup.
	expected, err := a.render(token)
	if err != nil || sha256.Sum256(expected) != a.Applied {
		return nil
	}
	return &savedLogin{port: int(address.Port()), token: token, builtinID: a.BuiltinID, ids: a.IDs}
}

func (f appFiles) bindingToken() (string, error) {
	var cfg struct {
		Providers map[string]struct {
			Token   string            `toml:"experimental_bearer_token"`
			Headers map[string]string `toml:"http_headers"`
		} `toml:"model_providers"`
	}
	if err := toml.Unmarshal(f.data, &cfg); err != nil {
		return "", err
	}
	p := cfg.Providers["seikogw"]
	if f.saved.Login {
		return p.Headers[server.CodexLoginHeader], nil
	}
	return p.Token, nil
}

// Caller holds d.mu. Never broaden the allowlist if an optional extra is gone.
func (d *Desktop) restoreLogin(login *savedLogin) {
	raw, err := d.codexCatalog(login.ids)
	if err != nil {
		d.codexBinding.BindLogin(login.token, login.builtinID, nil, nil)
		return
	}
	d.codexBinding.BindLogin(login.token, login.builtinID, login.ids, raw)
}
