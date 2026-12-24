package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestTasks(t *testing.T) {
	for _, tc := range []struct {
		arg      string
		code     int
		contains string
	}{
		{"list", 0, "stream-format"}, {"check stream-format", 0, "10"}, {"show stream-format", 0, "af4c9f9"},
		{"check stream-stop", 0, "17"}, {"show stream-stop", 0, "c9d1b12"},
		{"show ../bad", 2, ""}, {"run", 2, ""}, {"compare missing other", 2, ""}, {"prepare", 2, ""},
	} {
		var out, stderr bytes.Buffer
		if got := run(strings.Fields(tc.arg), &out, &stderr); got != tc.code || !strings.Contains(out.String(), tc.contains) {
			t.Fatal(tc, got, out.String(), stderr.String())
		}
	}
}
