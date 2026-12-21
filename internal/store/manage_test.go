package store

import (
	"github.com/yyy144250/seikogw/internal/config"
	"testing"
)

func TestManage(t *testing.T) {
	s := testStore(t)
	if err := s.AddProvider(t.Context(), config.Provider{Name: "a", URL: "https://example.org", KeyEnv: "SEIKOGW_PROVIDER_A"}); err != nil {
		t.Fatal(err)
	}
	if s.Edit(1, "b", "https://example.net") == nil || s.Remove(1, 0, nil) == nil {
		t.Fatal("unsafe change")
	}
	if s.Remove(1, 1, nil) != nil {
		t.Fatal("remove")
	}
	rows, _ := s.Catalog(t.Context())
	if rows[0].Enabled || s.Edit(1, "b", "http://localhost") != nil || s.Remove(1, 0, nil) != nil {
		t.Fatal("cleanup")
	}
}
