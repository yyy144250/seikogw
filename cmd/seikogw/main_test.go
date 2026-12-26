package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestCLI(t *testing.T) {
	for _, tc := range []struct {
		args  []string
		calls int
		fail  bool
		want  string
	}{
		{[]string{}, 1, false, ""}, {[]string{"start"}, 1, false, ""},
		{[]string{"version"}, 0, false, version}, {[]string{"--version"}, 0, false, version},
		{[]string{"--help"}, 0, false, "start"}, {[]string{"start", "--help"}, 0, false, "启动"},
		{[]string{"mcp", "--help"}, 0, false, "MCP"}, {[]string{"mcp", "--db"}, 0, true, ""}, {[]string{"mcp", "extra"}, 0, true, ""},
		{[]string{"oops"}, 0, true, ""}, {[]string{"start", "oops"}, 0, true, ""},
	} {
		t.Run("seikogw "+strings.Join(tc.args, " "), func(t *testing.T) {
			calls := 0
			cmd := newRootCommand(func(context.Context) error { calls++; return nil })
			var out bytes.Buffer
			cmd.SetOut(&out)
			cmd.SetErr(&out)
			cmd.SetArgs(tc.args)
			err := cmd.ExecuteContext(t.Context())
			if (err != nil) != tc.fail || calls != tc.calls || !strings.Contains(out.String(), tc.want) {
				t.Fatalf("calls=%d output=%q err=%v", calls, out.String(), err)
			}
		})
	}
}
