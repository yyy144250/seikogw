package local

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/yyy144250/seikogw/benchmarks"
	"github.com/yyy144250/seikogw/internal/bench"
)

// Go normally decodes absent and null numbers as zero, and null checks as false.
// Require explicit evidence on import. A recorded zero remains a valid duration.
func (r *Run) UnmarshalJSON(b []byte) error {
	type plain Run
	var v plain
	var fields struct {
		Elapsed json.RawMessage  `json:"elapsedNs"`
		Checks  map[string]*bool `json:"checks"`
	}
	if err := json.Unmarshal(b, &fields); err != nil {
		return err
	}
	if fields.Elapsed == nil {
		return errors.New("缺少 elapsedNs")
	}
	if bytes.Equal(fields.Elapsed, []byte("null")) {
		return errors.New("elapsedNs 未测量")
	}
	for _, ok := range fields.Checks {
		if ok == nil {
			return errors.New("断言缺少布尔值")
		}
	}
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	*r = Run(v)
	return nil
}

// Validate against local evidence, not only against the other report.
// This does not authenticate the producer of an imported file.
func (r Run) trustedDefinition() bool {
	c := r.Conditions
	e, err := bench.Load(benchmarks.Files, c.TaskID)
	if err != nil {
		return false
	}
	source, err := benchmarks.Files.ReadFile(c.TaskID + "/source.sha256")
	if err != nil || strings.TrimSpace(string(source)) != c.SourceSHA256 {
		return false
	}
	if _, err := hex.DecodeString(r.PatchSHA256); err != nil {
		return false
	}
	t := e.Task
	seen := map[string]bool{}
	for _, name := range r.Changed {
		if seen[name] || !slices.Contains(t.Editable, name) || slices.Contains(t.Protected, name) {
			return false
		}
		seen[name] = true
	}
	if c.Base != t.Base || c.TaskRevision != t.Revision || c.RuleRevision != t.Acceptance.Revision ||
		c.RulesSHA256 != fingerprint(e) || c.TimeoutSeconds != t.TimeoutSeconds || c.Policy != policy || c.Evidence != evidence || !slices.Equal(r.Assertions, e.Suite.Tests) {
		return false
	}
	// Monotonic measurement and serialized wall times may differ slightly.
	delta := r.Finished.Sub(r.Started) - time.Duration(r.ElapsedNS)
	return delta >= -time.Millisecond && delta <= time.Millisecond
}

const policy = "go-test-compile-v1/offline/readonly/cgo-off"
const evidence = "local/go-tool-test2json"
