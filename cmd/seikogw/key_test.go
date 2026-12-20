package main

import (
	"strings"
	"testing"
)

type testVault struct{ value string }

func (v *testVault) Put(_, _, s string) error { v.value = s; return nil }
func (v *testVault) Delete(_, _ string) error { v.value = ""; return nil }

func TestKeyCLI(t *testing.T) {
	tempDB(t)
	cli(t, "", false, "provider", "add", "local", "http://localhost")
	cli(t, "", false, "key", "add-env", "1", "work", "SEIKOGW_PROVIDER_WORK")
	cli(t, "", false, "key", "disable", "1", "1")
	cli(t, "", true, "key", "enable", "2", "1")
	if out := cli(t, "", false, "key", "list", "1"); out != "1\t\"work\"\tenv\tenabled=false\n" {
		t.Fatal(out)
	}
	v := new(testVault)
	c := keyCommand(v)
	c.SetArgs([]string{"add-stdin", "1", "backup"})
	c.SetIn(strings.NewReader("fake-input\r\n"))
	if err := c.ExecuteContext(t.Context()); err != nil || v.value != "fake-input" {
		t.Fatal("管道读取失败", err)
	}
	out := cli(t, "", false, "key", "list", "1")
	if strings.Contains(out, v.value) || !strings.Contains(out, "keychain") {
		t.Fatal("清单字段错误")
	}
	for _, s := range []string{"", "a\nb", strings.Repeat("x", 8193)} {
		if _, err := readSecret(strings.NewReader(s)); err == nil {
			t.Fatal("非法输入未拒绝")
		}
	}
}
