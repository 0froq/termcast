package tui

import (
	"path/filepath"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/0froq/termcast/internal/apps"
	"github.com/0froq/termcast/internal/config"
	"github.com/0froq/termcast/internal/store"
)

func TestReloadAppsCmdScansWhenDaemonUnavailable(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	st, err := store.Open(filepath.Join(dir, "apps.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	old := []apps.App{{Path: "/Applications/Old.app", Name: "Old", DisplayName: "Old", Names: []string{"Old"}}}
	if err := apps.SyncStore(st, old, time.Unix(1_700_000_000, 0)); err != nil {
		t.Fatal(err)
	}
	fresh := []apps.App{{Path: "/Applications/New.app", Name: "New", DisplayName: "New", Names: []string{"New"}}}
	m := &Model{
		cfg:        config.Default(),
		store:      st,
		nowFn:      time.Now,
		scanAppsFn: func() ([]apps.App, error) { return fresh, nil },
		input:      newInput(""),
		mode:       ModeRoot,
		usage:      map[string]store.Usage{},
		favorites:  map[string]bool{},
	}

	msg := m.reloadAppsCmd()()
	loaded, ok := msg.(appsLoadedMsg)
	if !ok || loaded.err != nil {
		t.Fatalf("reloadAppsCmd message = %#v", msg)
	}
	if len(loaded.list) != 1 || loaded.list[0].Name != "New" {
		t.Fatalf("loaded apps = %+v, want New", loaded.list)
	}
	_, _ = m.Update(loaded)
	if len(m.apps) != 1 || m.apps[0].Name != "New" {
		t.Fatalf("model apps = %+v, want New", m.apps)
	}
	cached, found, err := apps.LoadCached(st)
	if err != nil || !found || len(cached) != 1 || cached[0].Name != "New" {
		t.Fatalf("cached apps = %+v, found=%v, err=%v, want New", cached, found, err)
	}
}

func TestFocusTriggersAppReload(t *testing.T) {
	m := &Model{
		cfg:       config.Default(),
		input:     newInput(""),
		mode:      ModeRoot,
		usage:     map[string]store.Usage{},
		favorites: map[string]bool{},
		nowFn:     time.Now,
	}
	_, cmd := m.Update(tea.FocusMsg{})
	if cmd == nil {
		t.Fatal("FocusMsg returned nil command, want app reload")
	}
}
