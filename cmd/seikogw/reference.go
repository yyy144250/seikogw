package main

import (
	"fmt"
	"net/http"
	"time"

	models "github.com/yyy144250/seikogw/internal/catalog"
	"github.com/yyy144250/seikogw/internal/localfile"
)

// UpdateReference fetches the same anonymous document for every user.
func (d *Desktop) UpdateReference(clear bool) error {
	var ref models.Reference
	var at int64
	if !clear {
		client := http.Client{Timeout: 25 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		res, e := client.Get("https://models.dev/api.json")
		if e != nil {
			return e
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			return fmt.Errorf("models.dev HTTP %d", res.StatusCode)
		}
		ref, e = models.ReadReference(res.Body)
		if e != nil {
			return e
		}
		at = time.Now().Unix()
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	i, path, e := readIndex()
	if e != nil {
		return e
	}
	i.Reference, i.ReferenceAt = ref, at
	if e = localfile.Write(path, i); e != nil {
		return e
	}
	return d.reloadUnified()
}
