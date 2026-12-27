package tui

import (
	"fmt"
	"testing"
	"time"

	"github.com/0froq/termcast/internal/config"
	"github.com/0froq/termcast/internal/store"
)

func TestClipboardListKeepsTimeOrderDespiteUsage(t *testing.T) {
	st, err := store.Open(t.TempDir() + "/termcast.db")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()

	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	insert := func(text, hash string, at time.Time) int64 {
		id, _, err := st.UpsertClipboard(store.ClipboardItem{
			Kind: "text", Text: text, Hash: hash,
			CreatedAt: at, LastCopiedAt: at,
		})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	oldID := insert("old used", "hash-old", now.Add(-2*time.Hour))
	insert("middle", "hash-middle", now.Add(-1*time.Hour))
	insert("newest", "hash-newest", now)
	for i := 0; i < 10; i++ {
		if err := st.BumpUsage(fmt.Sprintf("clip:%d", oldID), now); err != nil {
			t.Fatal(err)
		}
	}

	m := New(Options{Config: config.Default(), Store: st, Now: func() time.Time { return now }})
	m.mode = ModeClipboard
	m.daemonRunning = true
	m.reloadClipboard()
	m.rebuildCandidates()
	m.recomputeRanked()

	want := []string{"newest", "middle", "old used"}
	if len(m.results) != len(want) {
		t.Fatalf("results = %+v, want %d items", m.results, len(want))
	}
	for i, title := range want {
		if m.results[i].Title != title {
			t.Fatalf("results[%d].Title = %q, want %q (order: %v)", i, m.results[i].Title, title, titlesOf(m.results))
		}
	}
}

func titlesOf(cands []Candidate) []string {
	out := make([]string, len(cands))
	for i, c := range cands {
		out[i] = c.Title
	}
	return out
}
