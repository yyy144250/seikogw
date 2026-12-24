package doctor

import (
	"net/http"
	"strings"
	"testing"
)

func TestRejectFalseSuccess(t *testing.T) {
	results := Run(func(http.RoundTripper) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) })
	})
	for _, r := range results {
		if r.Passed || r.Hint == "" {
			t.Fatal(r)
		}
	}
}
func TestStreamRequiresExactlyOneCompletion(t *testing.T) {
	delta := "data: " + `{"type":"response.output_text.delta","delta":"done"}` + "\n"
	end := "data: " + `{"type":"response.completed"}` + "\n"
	for _, in := range []string{delta, end + delta, delta + end + end, delta + "data: broken\n" + end} {
		if completed(strings.NewReader(in)) {
			t.Fatal(in)
		}
	}
}
