package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Explicit acceptance only. Never replace a nonempty client catalog.
func TestWorkBuddyDesktop(t *testing.T) {
	stop := os.Getenv("SEIKO_LIVE_WORKBUDDY_STOP_FILE")
	if !filepath.IsAbs(stop) {
		t.Skip("requires consent to restart WorkBuddy twice")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(home, ".workbuddy")
	file := filepath.Join(dir, "models.json")
	original, err := os.ReadFile(file)
	if err != nil || string(bytes.TrimSpace(original)) != "[]" {
		t.Fatal("expected empty WorkBuddy catalog")
	}
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b struct{ Model string }
		if json.NewDecoder(r.Body).Decode(&b) != nil || (b.Model != "demo" && b.Model != "other") {
			http.Error(w, "invalid", 400)
			return
		}
		fmt.Println("mock received", b.Model)
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintf(w, "data: {\"id\":\"test\",\"object\":\"chat.completion.chunk\",\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\",\"content\":\"LOCAL_%s\"},\"finish_reason\":null}]}\n\ndata: {\"id\":\"test\",\"object\":\"chat.completion.chunk\",\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n", b.Model)
	}))
	defer mock.Close()
	d, _, id := buddyFixture(t, mock.URL)
	t.Setenv("WORKBUDDY_CONFIG_DIR", dir)
	v, e := d.WorkBuddyState()
	if e != nil {
		t.Fatal(e)
	}
	port := freeCatalogPort(t)
	if e = d.SetWorkBuddy([]string{id, "api/1/1/other"}, port, v.Revision); e != nil {
		t.Fatal(e)
	}
	defer func() {
		v, e := d.WorkBuddyState()
		if e != nil {
			t.Fatal(e)
		}
		if e = d.SetWorkBuddy(nil, port, v.Revision); e != nil {
			t.Fatal(e)
		}
		after, e := os.ReadFile(file)
		if e != nil || string(bytes.TrimSpace(after)) != "[]" {
			t.Fatal("verify restored catalog")
		}
		if !bytes.Equal(after, original) {
			if e = os.WriteFile(file, original, 0600); e != nil {
				t.Fatal(e)
			}
		}
		if e = restartDesktopApp("WorkBuddy"); e != nil {
			t.Fatal(e)
		}
	}()
	if e = restartDesktopApp("WorkBuddy"); e != nil {
		t.Fatal(e)
	}
	fmt.Println("ready")
	for i := 0; i < 240; i++ {
		if _, e := os.Stat(stop); e == nil {
			return
		}
		time.Sleep(time.Second)
	}
}
