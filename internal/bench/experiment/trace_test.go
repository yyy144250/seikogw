package experiment

import (
	"encoding/json"
	"testing"
)

func TestUsageZero(t *testing.T) {
	for data, want := range map[string]bool{
		`{"Source":"fixture","Input":0,"Output":0}`:    true,
		`{"Source":"fixture","Input":null,"Output":0}`: false,
		`{"Source":"fixture","Input":0}`:               false,
		`{"Source":"fixture","Input":-9,"Output":1}`:   false,
		`null`: false,
	} {
		var usage *Usage
		if err := json.Unmarshal([]byte(data), &usage); err != nil || usage.Known() != want {
			t.Fatal(data, err)
		}
	}
}
