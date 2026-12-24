package deviceusage

import (
	"bytes"
	"encoding/json"
	"errors"
)

// ParseSnapshot checks framing and field names. Day.Merge validates bucket
// values, dates, identities and revisions before including them in a report.
func ParseSnapshot(data []byte) (Snapshot, error) {
	var s Snapshot
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if len(data) > 1<<20 || !json.Valid(data) || dec.Decode(&s) != nil {
		return Snapshot{}, errors.New("仅支持 SeikoGW 用量摘要，每份不超过 1 MiB")
	}
	return s, nil
}
