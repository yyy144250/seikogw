package trace

import (
	"strings"
	"testing"
)

func TestInspect(t *testing.T) {
	const raw = `{"Version":1,"Inbound":"high","Truncated":false,"Attempts":[{"Protocol":"/v1/responses","Effort":"high","Status":405},{"Protocol":"/v1/chat/completions","Effort":"unset","Status":200,"Fallback":true}]}`
	for effort, want := range map[string]int{"unset": 2, "none": 2, "high": 0, "unknown": 0, "other": 0} {
		r, err := Inspect(strings.NewReader(strings.Replace(raw, "unset", effort, 1)))
		if err != nil || r.FirstChange != want || r.Incomplete != (effort == "unknown" || effort == "other") {
			t.Fatal(r, err)
		}
	}
	for _, bad := range []string{raw + raw, strings.Replace(raw, "unset", "private", 1), strings.Replace(raw, "405", "666", 1), strings.Replace(raw, "/v1/responses", "/private", 1), strings.Replace(raw, "Inbound", "Account", 1), strings.Repeat(" ", 16<<10) + raw} {
		if _, err := Inspect(strings.NewReader(bad)); err == nil {
			t.Fatal("accepted invalid input")
		}
	}
}
