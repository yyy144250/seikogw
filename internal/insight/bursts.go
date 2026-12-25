package insight

import (
	"fmt"
	"sort"
	"time"
)

// Bursts summarise symptoms in newest-first journal order. No recovery or
// root cause is inferred, even for entries with the same visible labels.
type Burst struct {
	Group                          string `json:"-"`
	Client, Model, Purpose, Sample string
	First, Last                    int64
	Status, Count                  int
}
type symptomKey struct {
	client, model, purpose, device, account, target, task, revision, path, protocol, source, project string
	provider                                                                                         int64
	builtin                                                                                          bool
}
type Bursts struct {
	complete []Burst
	recent   map[symptomKey]*Burst
}

const BurstWindow = 10 * time.Minute

func (b *Bursts) Observe(e *Event) {
	if e.Client == "" || e.Model == "" || e.RelayOnly {
		return
	}
	if b.recent == nil {
		b.recent = map[symptomKey]*Burst{}
	}
	k := symptomKey{e.Client, e.Model, e.Purpose, e.OriginDevice, e.AccountRef, e.Upstream, e.Task.ID, e.LauncherRevision, e.Path, e.Protocol, e.SourceKind, e.ProjectID, e.Provider, e.CodexBuiltin}
	r, seen := b.recent[k]
	if seen && r == nil {
		return
	}
	if e.Result() != "failure" || seen && (r.Status != e.Status || r.Last-e.At > BurstWindow.Milliseconds()) {
		if seen && r.Count >= 3 {
			b.complete = append(b.complete, *r)
		}
		b.recent[k] = nil
		return
	}
	if !seen {
		r = &Burst{Group: Fingerprint(fmt.Sprintf("%#v/%d", k, e.Status)), Client: e.Client, Model: e.Model, Purpose: e.Purpose, Status: e.Status, Last: e.At, Sample: e.ID}
		b.recent[k] = r
	}
	r.First = e.At
	r.Count++
}
func (b *Bursts) Latest() []Burst {
	all := append([]Burst(nil), b.complete...)
	for _, r := range b.recent {
		if r != nil && r.Count >= 3 {
			all = append(all, *r)
		}
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].Last == all[j].Last {
			return all[i].Sample < all[j].Sample
		}
		return all[i].Last > all[j].Last
	})
	return all[:min(5, len(all))]
}
