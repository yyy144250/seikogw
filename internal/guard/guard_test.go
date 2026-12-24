package guard

import (
	"strings"
	"testing"
)

func TestCompare(t *testing.T) {
	a := `{"model":"m","messages":[{"role":"system", "content":"a"},{"role":"user","content":"long message"}],"tools":[]}`
	b := `{"model":"m","messages":[{"role":"system","content":"abcd"}],"tools":[{}]}`
	r, err := Compare(strings.NewReader(a), strings.NewReader(b))
	if err != nil || r.Growth != 5 || r.After.Tools != 4 {
		t.Fatal(r, err)
	}
	for _, s := range []string{"{}", b + "!", strings.Repeat(" ", 2<<20) + b, `{"model":"m","input":"hi"}`, `{"model":"b","messages":[]}`, `{"model":"m","messages":[],"tools":true}`} {
		if _, err := Compare(strings.NewReader(a), strings.NewReader(s)); err == nil {
			t.Fatal("invalid comparison accepted")
		}
	}
}
