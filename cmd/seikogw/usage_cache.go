package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/yyy144250/seikogw/internal/deviceusage"
	"github.com/yyy144250/seikogw/internal/peer"
)

// Embedded link fields keep compatibility with pre-cache connection files.
type savedConnection struct {
	peer.SavedLink
	Days map[string]cachedUsage `json:",omitempty"`
}

func validDays(days map[string]cachedUsage) bool {
	if len(days) > 8 {
		return false
	}
	exit := ""
	for day, c := range days {
		if _, e := time.Parse(time.DateOnly, day); e != nil || c.At <= 0 || c.At > time.Now().UnixMilli() || exit != "" && exit != c.Snapshot.Exit {
			return false
		}
		if _, e := (deviceusage.Day{}).Merge(day, c.Snapshot); e != nil {
			return false
		}
		exit = c.Snapshot.Exit
	}
	return true
}

// Export revisions increment on each read. Compare content independently,
// but still return the new revision for ordering concurrent links to one exit.
func dayTag(s deviceusage.Snapshot) string {
	s.Revision = 0
	b, _ := json.Marshal(s)
	return fmt.Sprintf("%x", sha256.Sum256(b))
}
func writeDay(w http.ResponseWriter, r *http.Request, raw string) {
	w.Header().Set("Content-Type", "application/json")
	if tag := r.URL.Query().Get("known"); tag != "" {
		var s deviceusage.Snapshot
		if json.Unmarshal([]byte(raw), &s) == nil && tag == dayTag(s) {
			w.Header().Set("Seiko-Revision", strconv.FormatInt(s.Revision, 10))
			w.WriteHeader(http.StatusNotModified)
			return
		}
	}
	w.Write([]byte(raw))
}
