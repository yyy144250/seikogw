package store

import (
	"fmt"
	"path/filepath"
	"testing"
)

func TestConcurrentFirstOpen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fresh.db")
	const workers = 8
	start := make(chan struct{})
	results := make(chan error, workers)
	for range workers {
		go func() {
			<-start
			s, err := Open(path)
			if err == nil {
				var version int
				err = s.db.QueryRow("PRAGMA user_version").Scan(&version)
				if err == nil && version != len(migrations) {
					err = fmt.Errorf("version = %d, want %d", version, len(migrations))
				}
				if e := s.Close(); err == nil {
					err = e
				}
			}
			results <- err
		}()
	}
	close(start)
	for range workers {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
}
