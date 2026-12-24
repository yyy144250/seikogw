package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCostCLI(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sample.json")
	const id = "00000000-0000-4000-8000-000000000001"
	data := `{"Version":1,"Day":"2026-12-23","Revision":1,"Exit":"` + id + `","Buckets":[{"Origin":"` + id + `","Hour":1,"Requests":2,"Known":1,"Priced":1,"Cost":0.25}]}`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if run([]string{"-json", "-bill-usd", "1", path, path}, &output, &output) != 0 || !strings.Contains(output.String(), `"billMinusPricedUSD":0.75`) || strings.Contains(output.String(), id) {
		t.Fatal(output.String())
	}
	output.Reset()
	if run([]string{path}, &output, &output) != 0 || !strings.Contains(output.String(), "已计价 1/2") || strings.Contains(output.String(), "账单减") {
		t.Fatal(output.String())
	}
}
