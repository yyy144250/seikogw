package local

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestIntegrity(t *testing.T) {
	s := fixture(t, "reasoning-effort")
	c, _ := s.Candidate("fixed")
	r := s.Record(t.Context(), c)
	if r.Status != Passed {
		t.Fatal(r)
	}
	raw, _ := json.Marshal(r)
	for _, key := range []string{"missing", "null", "both", "duplicate", "rules", "unknown", "invalid", "check-null", "time"} {
		t.Run(key, func(t *testing.T) {
			var obj map[string]any
			json.Unmarshal(raw, &obj)
			names := obj["assertions"].([]any)
			checks := obj["checks"].(map[string]any)
			switch key {
			case "missing":
				delete(obj, "elapsedNs")
			case "null":
				obj["elapsedNs"] = nil
			case "check-null":
				checks[names[0].(string)] = nil
				obj["status"] = "failed"
			case "both":
				obj["assertions"] = names[:2]
				for _, n := range names[2:] {
					delete(checks, n.(string))
				}
			case "duplicate":
				names[0] = names[1]
			case "unknown":
				obj["conditions"].(map[string]any)["taskId"] = "missing"
			case "rules":
				obj["conditions"].(map[string]any)["rulesSha256"] = strings.Repeat("1", 64)
			case "invalid":
				obj["patchSha256"] = strings.Repeat("g", 64)
			case "time":
				obj["elapsedNs"] = 8
			}
			b, _ := json.Marshal(obj)
			var x Run
			if json.Unmarshal(b, &x) == nil && (CompareRuns(x, x).Confidence == Comparable || CompareRuns(r, x).Confidence == Comparable) {
				t.Error("accepted incomplete record")
			}
		})
	}
}
func TestHarmlessLog(t *testing.T) {
	s := fixture(t, "stream-format")
	s.exercise.Acceptance = bytes.Replace(s.exercise.Acceptance, []byte("func TestPlanStreamFormat(t *testing.T) {"), []byte("func TestPlanStreamFormat(t *testing.T) {\n t.Log(\"permission denied\")"), 1)
	c, _ := s.Candidate("fixed")
	if got := s.Execute(t.Context(), c); got.Status != Passed {
		t.Fatal(got.Status)
	}
}
