//go:build darwin && cgo

package discovery

import (
	"os"
	"slices"
	"testing"
)

func TestBonjourLocalOnly(t *testing.T) {
	if os.Getenv("SEIKO_TEST_BONJOUR") != "1" {
		t.Skip("opt in to macOS local-only service test")
	}
	const local = ^uint32(0)
	const id = "abcd01234567"
	close, err := register(local, 12432, id)
	if err != nil {
		t.Fatal(err)
	}
	defer close()
	names, err := browse(local)
	if err != nil || !slices.Contains(filter(names, ""), id) {
		t.Fatal(err, names)
	}
	close()
}
