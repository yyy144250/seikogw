package discovery

import (
	"slices"
	"testing"
)

func TestFilter(t *testing.T) {
	got := filter([]string{"bad", "SeikoGW-0123456789ab", "SeikoGW-0123456789ab", "SeikoGW-123456789abc", "SeikoGW-123456789abz"}, "123456789abc")
	if !slices.Equal(got, []string{"0123456789ab"}) {
		t.Fatal(got)
	}
	if _, err := Publish("127.0.0.1:1", "0123456789ab"); err == nil {
		t.Fatal("loopback")
	}
}
