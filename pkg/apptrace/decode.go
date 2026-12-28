package apptrace

import (
	"bytes"
	"encoding/json"
	"time"
	"unicode/utf8"
)

// Decode accepts only the v1 field set. encoding/json alone accepts repeated
// keys, case aliases, null and missing zero-valued numbers.
func Decode(data []byte, now time.Time) (Run, error) {
	var r Run
	if len(data) > MaxBytes || !utf8.Valid(data) || json.Unmarshal(data, &r) != nil || r.Validate(now) != nil {
		return Run{}, ErrInvalid
	}
	d := json.NewDecoder(bytes.NewReader(data))
	if !object(d, "run") {
		return Run{}, ErrInvalid
	}
	return r, nil
}

var fields = map[string]map[string]bool{
	"run":   {"version": true, "app": true, "environment": true, "traceId": true, "name": true, "status": true, "startedAt": true, "durationMs": true, "spans": true, "dropped": false},
	"span":  {"id": true, "parentId": false, "name": true, "kind": true, "status": true, "startMs": true, "durationMs": true, "provider": false, "model": false, "requestId": false, "usage": false},
	"usage": {"input": true, "output": true, "cached": false, "reasoning": false},
}

func object(d *json.Decoder, kind string) bool {
	if t, err := d.Token(); err != nil || t != json.Delim('{') {
		return false
	}
	seen := map[string]bool{}
	for d.More() {
		token, _ := d.Token()
		key, ok := token.(string)
		_, allowed := fields[kind][key]
		if !ok || !allowed || seen[key] {
			return false
		}
		seen[key] = true
		switch key {
		case "spans":
			if t, _ := d.Token(); t != json.Delim('[') {
				return false
			}
			for d.More() {
				if !object(d, "span") {
					return false
				}
			}
			if t, _ := d.Token(); t != json.Delim(']') {
				return false
			}
		case "usage":
			if !object(d, "usage") {
				return false
			}
		default:
			value, err := d.Token()
			if err != nil || value == nil || value == "" || key == "dropped" && value == float64(0) {
				return false
			}
		}
	}
	for field, required := range fields[kind] {
		if required && !seen[field] {
			return false
		}
	}
	t, err := d.Token()
	return err == nil && t == json.Delim('}')
}
