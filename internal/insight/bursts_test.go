package insight

import (
	"fmt"
	"testing"
)

func TestBurstBoundaries(t *testing.T) {
	for _, stop := range []int{200, 499, 429} {
		var b Bursts
		for i := range 38 {
			e := Event{ID: fmt.Sprint(i), Status: 502, Model: "m", Client: "codex-login", Purpose: "title", At: 1000000 - int64(i*100)}
			if i == 4 {
				e.Purpose = "review"
			}
			if i == 31 {
				e.Status = stop
			}
			b.Observe(&e)
		}
		if got := b.Latest(); len(got) != 1 || got[0].Count != 30 || got[0].Sample != "0" {
			t.Fatal(got)
		}
	}
	var b Bursts
	for _, at := range []int64{700000, 699900, 99000} {
		b.Observe(&Event{ID: "x", At: at, Client: "codex", Model: "m", Status: 401})
	}
	if len(b.Latest()) != 0 {
		t.Fatal("window")
	}
}
