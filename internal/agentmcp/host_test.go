//go:build darwin || linux

package agentmcp

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/yyy144250/seikogw/internal/store"
)

func socketDir(t *testing.T) string {
	dir, err := os.MkdirTemp("/tmp", "sgw-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	return dir
}

func TestRevocation(t *testing.T) {
	dir := socketDir(t)
	db, err := store.Open(filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var h, other Host
	if _, err := connect(dir); err == nil {
		t.Fatal("default open")
	}
	if err := h.Enable(dir, db, false); err != nil {
		t.Fatal(err)
	}
	defer h.Disable()
	if err := other.Enable(dir, db, true); err == nil {
		other.Disable()
		t.Fatal("took over socket")
	}
	old, err := connect(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer old.c.Close()
	q := query{Tool: "today_usage"}
	if _, err = old.call(t.Context(), q); err != nil {
		t.Fatal(err)
	}
	if v := h.Activity(); v.Clients != 1 || v.Calls != 1 || v.LastCall <= 0 {
		t.Fatal(v)
	}
	h.Disable()
	if v := h.Activity(); v != (Activity{}) {
		t.Fatal(v)
	}
	if err = h.Enable(dir, db, true); err != nil {
		t.Fatal(err)
	}
	if _, err = old.call(t.Context(), q); err == nil {
		t.Fatal("reconnected after revocation")
	}
	fresh, err := connect(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer fresh.c.Close()
	if _, err = fresh.call(t.Context(), q); err != nil {
		t.Fatal(err)
	}
}

func TestPrivateDirectory(t *testing.T) {
	dir := socketDir(t)
	link := filepath.Join(dir, "link")
	if err := os.Symlink(dir, link); err != nil {
		t.Fatal(err)
	}
	if _, _, err := listen(link); err == nil {
		t.Fatal("followed symlink")
	}
	if err := os.Chmod(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if _, _, err := listen(dir); err == nil {
		t.Fatal("shared directory")
	}
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(link, endpoint(dir)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := listen(dir); err == nil {
		t.Fatal("accepted socket symlink")
	}
}
