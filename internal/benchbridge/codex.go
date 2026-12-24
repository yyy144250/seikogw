// Package benchbridge connects experiment runners to a per-trial, local-only gateway.
package benchbridge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	exp "github.com/yyy144250/seikogw/internal/bench/experiment"
	"github.com/yyy144250/seikogw/internal/bench/local"
)

// No inherited login, project config, shell or shared Codex home.
func codex(ctx context.Context, in exp.Input, url, key string) exp.Generation {
	fail := func(s string) exp.Generation { return exp.Generation{Problem: s} }
	home := filepath.Join(filepath.Dir(in.Directory), "agent")
	if os.Mkdir(home, 0700) != nil {
		return fail("home_unavailable")
	}
	cli, err := exec.LookPath(local.Tool(ctx, "codex"))
	if err != nil {
		return fail("cli_missing")
	}
	command := func(args ...string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, cli, args...)
		cmd.Dir = in.Directory
		cmd.Env = []string{"HOME=" + home, "CODEX_HOME=" + home, "PATH=" + os.Getenv("PATH"), "SEIKO_CLIENT_KEY=" + key, "NO_PROXY=127.0.0.1", "HTTPS_PROXY=http://127.0.0.1:1", "HTTP_PROXY=http://127.0.0.1:1"}
		local.Control(cmd)
		return cmd
	}
	version, err := command("--version").Output()
	if err != nil || strings.TrimSpace(string(version)) != "codex-cli "+in.Config.AgentVersion {
		return fail("cli_version_mismatch")
	}
	settings := fmt.Sprintf(`model_provider = "seiko"
model = %q
model_reasoning_effort = %q
check_for_update_on_startup = false
[model_providers.seiko]
name = "SeikoGW"
base_url = "%s/v1"
env_key = "SEIKO_CLIENT_KEY"
wire_api = "responses"
request_max_retries = 0
stream_max_retries = 0
[analytics]
enabled = false
`, in.Config.Model, in.Trial.Effort, url)
	if os.WriteFile(filepath.Join(home, "config.toml"), []byte(settings), 0600) != nil {
		return fail("config_failed")
	}
	output := filepath.Join(home, "candidate.json")
	prompt := in.Brief + "\nAllowed: " + strings.Join(in.Editable, ", ") + ". Do not use tools. Return a single JSON object with a patch field containing the unified diff."
	cmd := command("exec", "--ephemeral", "--skip-git-repo-check", "--sandbox", "read-only", "-o", output, prompt)
	if cmd.Run() != nil {
		return fail("cli_exit")
	}
	f, err := os.Open(output)
	if err != nil {
		return fail("missing_output")
	}
	defer f.Close()
	return capture(f)
}

// Framing avoids treating a truncated diff or CLI-added newline as a patch.
func capture(r io.Reader) exp.Generation {
	const limit = 3 * exp.MaxPatch
	b, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil || len(b) > limit {
		return exp.Generation{Problem: "too_large"}
	}
	var msg struct {
		Patch *string `json:"patch"`
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	err = d.Decode(&msg)
	if errors.Is(err, io.ErrUnexpectedEOF) {
		return exp.Generation{Problem: "truncated"}
	}
	if err != nil || msg.Patch == nil || d.Decode(new(any)) != io.EOF {
		return exp.Generation{Problem: "invalid_output"}
	}
	if len(*msg.Patch) > exp.MaxPatch {
		return exp.Generation{Problem: "too_large"}
	}
	if *msg.Patch == "" {
		return exp.Generation{Problem: "no_change"}
	}
	return exp.Generation{Patch: []byte(*msg.Patch)}
}
