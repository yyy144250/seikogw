package bench

import (
	"github.com/yyy144250/seikogw/benchmarks"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

func TestLoad(t *testing.T) {
	const id = "stream-format"
	e, err := Load(benchmarks.Files, id)
	if err != nil || len(e.Suite.Tests) != 10 {
		t.Fatal(err)
	}
	if _, err := Load(benchmarks.Files, "../stream-format"); err == nil {
		t.Fatal("unsafe id")
	}
	files := fstest.MapFS{}
	for _, name := range []string{"task.json", "suite.json", "acceptance.go.txt"} {
		b, _ := fs.ReadFile(benchmarks.Files, id+"/"+name)
		files[id+"/"+name] = &fstest.MapFile{Data: b}
	}
	task := files[id+"/task.json"]
	raw := string(task.Data)
	for _, pair := range [][2]string{{"120", "0"}, {e.Task.Base, "HEAD"}, {"chat.go", "../bad.go"}, {"chat.go", "stream_format_test.go"}, {"TestPlanStreamFormat", "TestOther"}, {`"version": 1`, `"version": 2`}, {`"revision": 1`, `"revision": 1,"cmd": "ls"`}} {
		task.Data = []byte(strings.Replace(raw, pair[0], pair[1], 1))
		if _, err := Load(files, id); err == nil {
			t.Fatal(pair)
		}
	}
}
