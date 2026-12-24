package local

import (
	"bytes"
	"errors"
)

// ReviewedPatch binds explicit trust to the exact bytes applied later.
// A digest verifies the selection, not the safety of code in a patch.
func ReviewedPatch(data []byte, approved string) (Candidate, error) {
	if len(data) == 0 || len(data) > 2<<20 || digest(data) != approved {
		return Candidate{}, errors.New("补丁为空、过大或与确认的 SHA256 不一致")
	}
	return Candidate{Name: "reviewed-" + approved[:12], patch: bytes.Clone(data)}, nil
}
