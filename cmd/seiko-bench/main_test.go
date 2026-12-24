package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestCLI(t *testing.T) {
	write := func(name, data string) string {
		path := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	spec := write("suite", `{"version":1,"package":"p","tests":["t"]}`)
	pass := write("pass", `{"Package":"p","Test":"t","Action":"pass"}{"Package":"p","Action":"pass"}`)
	fail := write("fail", `{"Package":"p","Test":"t","Action":"fail"}{"Package":"p","Action":"fail"}`)
	for want, file := range []string{pass, fail, write("bad", "partial")} {
		var out, err bytes.Buffer
		if code := run([]string{"-json", spec, fail, file}, &out, &err); code != want || (want != 2 && !json.Valid(out.Bytes())) || (want == 2 && out.Len() != 0) {
			t.Fatal(code, out.String(), err.String())
		}
	}
}
