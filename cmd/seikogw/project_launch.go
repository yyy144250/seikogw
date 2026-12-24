package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"

	"github.com/google/uuid"
	"github.com/yyy144250/seikogw/internal/server"
)

type projectLaunchView struct {
	Project string
	Entry   launcher
}

// OpenProjectClient binds only a fresh local grant. A regular launcher can
// still serve any number of terminals without inheriting this selection.
func (d *Desktop) OpenProjectClient(client, revision string) error {
	if client != "codex" || revision == "" || d.chooseWork == nil {
		return errors.New("请在统一网关中配置 Codex CLI")
	}
	dir, err := d.chooseWork()
	if err != nil || dir == "" {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	l, ok := d.launch[client]
	if !ok || d.srv == nil || d.active == 0 || d.shared == nil || d.route != unifiedRoute || l.Revision != revision || l.token != "" || l.Paused || l.catalog != "" {
		return errors.New("接入配置不可用或已改变，请刷新后重新选择")
	}
	content, err := os.ReadFile(l.path)
	if err != nil || !bytes.Equal(content, l.content) {
		return errors.New("启动器已改变，请重新接入")
	}
	label, head, err := identifyProject(dir)
	if err != nil {
		return err
	}
	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()

	id, token := uuid.NewString(), uuid.NewString()
	path := filepath.Join(d.dir, "project-"+id)
	access := path + ".key"
	// Never give a reusable command to the UI or change a shared launcher's
	// access file. Use the exact same Codex configuration with a new grant.
	old := []byte("key=$(cat " + quote(l.access) + ")\n")
	if bytes.Count(content, old) != 1 {
		return errors.New("无法准备专属终端")
	}
	content = bytes.Replace(content, old, []byte("key=$(cat "+quote(access)+")\n"), 1)
	published := false
	defer func() {
		if !published {
			d.clients.entries.Delete(token)
			os.Remove(path)
			os.Remove(access)
		}
	}()
	if os.WriteFile(access, []byte(token), 0600) != nil || atomicWrite(path, content) != nil {
		return errors.New("无法准备专属终端")
	}
	key := "launcher:" + id
	if err = db.LinkProject(key, label, head); err != nil {
		return err
	}
	entry := server.Launcher{Latest: new(atomic.Pointer[server.LauncherResult]), Client: client, Model: l.Model, Revision: id}
	d.clients.entries.Store(token, server.LauncherHandler(d.shared, entry, token, d.token))
	if err = d.openAt(dir, path); err != nil {
		return errors.Join(err, db.LinkProject(key, "", ""))
	}
	d.launchKeys[id] = token
	d.projectLaunches = append(d.projectLaunches, launcher{Revision: id, Opened: true, Name: client, Model: l.Model, latest: entry.Latest, path: path, access: access})
	published = true
	return nil
}
