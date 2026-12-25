package tui

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/0froq/termcast/internal/config"
	"github.com/0froq/termcast/internal/store"
)

func newPinTestModel(t *testing.T, st *store.Store) *Model {
	t.Helper()
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	m := &Model{
		cfg:       config.Default(),
		store:     st,
		width:     100,
		height:    30,
		nowFn:     func() time.Time { return now },
		usage:     map[string]store.Usage{},
		favorites: map[string]bool{},
		input:     newInput(""),
		mode:      ModeRoot,
	}
	m.appCandidates = []Candidate{
		{Key: "app:a", Title: "Alpha", Subtitle: "App", Texts: []string{"Alpha"}, Weight: 1},
		{Key: "app:b", Title: "Beta", Subtitle: "App", Texts: []string{"Beta"}, Weight: 0.9},
		{Key: "app:c", Title: "Gamma", Subtitle: "App", Texts: []string{"Gamma"}, Weight: 0.8},
	}
	m.rebuildCandidates()
	m.recomputeRanked()
	return m
}

func selectedIndexByKey(results []Candidate, key string) int {
	for i, c := range results {
		if c.Key == key {
			return i
		}
	}
	return -1
}

func TestPinPrefixShowsSameListAsRoot(t *testing.T) {
	m := newPinTestModel(t, nil)
	rootKeys := resultKeys(m.results)

	m.input.SetValue("pin ")
	m.onInputChanged()
	if m.mode != ModePin {
		t.Fatalf("mode after pin space = %v, want ModePin", m.mode)
	}
	if got := resultKeys(m.results); !reflect.DeepEqual(got, rootKeys) {
		t.Fatalf("pin list = %v, want same list as root %v", got, rootKeys)
	}

	m.input.SetValue("beta")
	m.onInputChanged()
	if m.mode != ModePin || m.query != "beta" {
		t.Fatalf("pin beta mode=%v query=%q, want ModePin and beta", m.mode, m.query)
	}
	if len(m.results) == 0 || m.results[0].Key != "app:b" {
		t.Fatalf("pin beta results = %v, want app:b first", resultKeys(m.results))
	}
}

func TestPinModeEnterTogglesFavorite(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "pin.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	m := newPinTestModel(t, st)
	ran := false
	m.appCandidates[1].Actions = []Action{{
		Label: "Open",
		Run: func(*Model) tea.Cmd {
			ran = true
			return nil
		},
	}}
	m.rebuildCandidates()
	m.recomputeRanked()
	m.input.SetValue("pin ")
	m.onInputChanged()
	m.selected = selectedIndexByKey(m.results, "app:b")
	if m.selected < 0 {
		t.Fatal("app:b missing from pin list")
	}

	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd != nil {
		t.Fatalf("pin enter command = %T, want nil", cmd)
	}
	if ran {
		t.Fatal("Enter in pin mode ran the candidate action, want toggle favorite only")
	}
	if !m.favorites["app:b"] || m.statusInfo != "Pinned to top" {
		t.Fatalf("favorites = %v status = %q, want app:b pinned", m.favorites, m.statusInfo)
	}
	if len(m.results) == 0 || m.results[0].Key != "app:b" || m.results[m.selected].Key != "app:b" {
		t.Fatalf("after pin results = %v selected = %d, want app:b first and selected", resultKeys(m.results), m.selected)
	}
	if _, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter}); cmd != nil {
		t.Fatalf("unpin enter command = %T, want nil", cmd)
	}
	if m.favorites["app:b"] || m.statusInfo != "Unpinned" {
		t.Fatalf("favorites = %v status = %q, want app:b unpinned", m.favorites, m.statusInfo)
	}
	saved, err := st.ListFavorites()
	if err != nil {
		t.Fatal(err)
	}
	if saved["app:b"] {
		t.Fatal("unpinned app:b still persisted")
	}
}

func TestPinModeEnterClearsQueryAndStaysInPinMode(t *testing.T) {
	m := newPinTestModel(t, nil)
	m.input.SetValue("pin ")
	m.onInputChanged()
	m.input.SetValue("beta")
	m.onInputChanged()
	if m.mode != ModePin || m.query != "beta" {
		t.Fatalf("before enter mode=%v query=%q, want ModePin and beta", m.mode, m.query)
	}
	if len(m.results) == 0 || m.results[0].Key != "app:b" {
		t.Fatalf("filtered pin results = %v, want app:b first", resultKeys(m.results))
	}

	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.mode != ModePin {
		t.Fatalf("mode after pin = %v, want ModePin", m.mode)
	}
	if m.query != "" || m.input.Value() != "" {
		t.Fatalf("after pin query=%q input=%q, want both cleared", m.query, m.input.Value())
	}
	if len(m.results) != len(m.candidates) || m.results[m.selected].Key != "app:b" {
		t.Fatalf("after pin results=%v selected=%d, want full list with app:b selected", resultKeys(m.results), m.selected)
	}
}

func TestPinModeEnterPersistsFavorite(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "pin.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	m := newPinTestModel(t, st)
	m.input.SetValue("pin ")
	m.onInputChanged()
	m.selected = selectedIndexByKey(m.results, "app:b")
	if m.selected < 0 {
		t.Fatal("app:b missing from pin list")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	saved, err := st.ListFavorites()
	if err != nil {
		t.Fatal(err)
	}
	if !saved["app:b"] {
		t.Fatal("pinned app:b was not persisted")
	}
}

func TestPinnedEntryRanksTopWithEmptyAndTypedQuery(t *testing.T) {
	m := newPinTestModel(t, nil)
	m.toggleFavorite("app:b")

	m.query = ""
	m.rebuildCandidates()
	m.recomputeRanked()
	if len(m.results) == 0 || m.results[0].Key != "app:b" {
		t.Fatalf("empty query results = %v, want pinned app:b first", resultKeys(m.results))
	}

	m.query = "a"
	m.rebuildCandidates()
	m.recomputeRanked()
	if len(m.results) == 0 || m.results[0].Key != "app:b" {
		t.Fatalf("query a results = %v, want pinned app:b first", resultKeys(m.results))
	}
}
