package bench

import (
	"encoding/json"
	"strings"
	"testing"
)

const manifest = `{"version":1,"package":"pkg","tests":["a","b"]}`
const first = `{"Package":"pkg","Action":"pass","Test":"a"}`
const second = `{"Package":"pkg","Action":"fail","Test":"b"}`
const end = `{"Package":"pkg","Action":"fail"}`
const baseline = first + second + end

func compare(s, a, b string) (Report, error) {
	return Compare(strings.NewReader(s), strings.NewReader(a), strings.NewReader(b))
}
func TestScores(t *testing.T) {
	candidate := first + strings.ReplaceAll(second+end, "fail", "pass")
	r, err := compare(manifest, `{"Package":"pkg","Action":"output","Output":"private"}`+baseline, candidate)
	data, _ := json.Marshal(r)
	if err != nil || r.Before != 1 || r.After != 2 || r.Fixed != 1 || r.Regressed != 0 || r.Rows[0].Test != "a" || strings.Contains(string(data), "private") {
		t.Fatal(r, err)
	}
	r, err = compare(manifest, candidate, baseline)
	if err != nil || r.Regressed != 1 || r.Fixed != 0 {
		t.Fatal(r, err)
	}
}
func TestInvalidRuns(t *testing.T) {
	for _, s := range []string{"", first + end, baseline + end, first + second, first + baseline, strings.Replace(baseline, "pass", "skip", 1), strings.ReplaceAll(baseline, "pkg", "another"), first + second + strings.Replace(end, "fail", "pass", 1), baseline + "bad"} {
		if _, err := compare(manifest, baseline, s); err == nil {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"", manifest + manifest, strings.Replace(manifest, "1", "2", 1), strings.Replace(manifest, `"a"`, `"b"`, 1)} {
		if _, err := compare(s, baseline, baseline); err == nil {
			t.Fatal(s)
		}
	}
}
