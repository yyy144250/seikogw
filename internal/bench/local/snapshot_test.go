package local

import (
	"archive/tar"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T, id string) Snapshot {
	t.Helper()
	s, err := Prepare(t.Context(), "../../..", id)
	if err != nil {
		shallow, _ := git(t.Context(), "../../..", "rev-parse", "--is-shallow-repository").Output()
		if strings.TrimSpace(string(shallow)) == "true" {
			t.Skip(err)
		}
		t.Fatal(err)
	}
	return s
}
func TestSnapshot(t *testing.T) {
	s := fixture(t, "stream-format")
	parent := t.TempDir()
	for _, name := range []string{"partial", "fixed", "base"} {
		dir := filepath.Join(parent, name)
		if err := s.Materialize(dir); err != nil {
			t.Fatal(err)
		}
		if s.Materialize(dir) == nil {
			t.Fatal("overwrote existing")
		}
		for _, absent := range []string{".git", "internal/server/stream_format_test.go", "internal/server/stream_format.go"} {
			if _, err := os.Stat(filepath.Join(dir, absent)); !os.IsNotExist(err) {
				t.Fatal(absent)
			}
		}
		c, err := s.Candidate(name)
		if err != nil {
			t.Fatal(err)
		}
		changed, err := s.apply(t.Context(), dir, c)
		if err != nil || len(changed) != map[string]int{"partial": 1, "fixed": 2, "base": 0}[name] {
			t.Fatal(name, changed, err)
		}
	}
	dir := filepath.Join(parent, "base")
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.apply(t.Context(), dir, Candidate{}); !errors.Is(err, errProtected) {
		t.Fatal(err)
	}
	if _, err := s.apply(t.Context(), dir, Candidate{patch: []byte("bad")}); !errors.Is(err, errPatch) {
		t.Fatal(err)
	}
}
func TestUnsafeArchive(t *testing.T) {
	for _, name := range []string{"../outside", "/outside", ".git/config", "a/.git/config", "symlink"} {
		var buf bytes.Buffer
		w := tar.NewWriter(&buf)
		h := &tar.Header{Name: name}
		if name == "symlink" {
			h.Typeflag = tar.TypeSymlink
			h.Linkname = "../outside"
		}
		if err := w.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		w.Close()
		if _, err := unpack(buf.Bytes()); err == nil {
			t.Fatal(name)
		}
	}
}

func TestReviewedPatch(t *testing.T) {
	b := []byte("verified")
	if _, err := ReviewedPatch(b, "wrong"); err == nil {
		t.Fatal("digest mismatch")
	}
	c, err := ReviewedPatch(b, digest(b))
	b[0] = '!'
	if err != nil || string(c.patch) != "verified" {
		t.Fatal(c, err)
	}
}
