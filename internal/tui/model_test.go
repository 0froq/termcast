package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/0froq/termcast/internal/apps"
	"github.com/0froq/termcast/internal/emoji"
	"github.com/0froq/termcast/internal/files"
	"github.com/0froq/termcast/internal/store"
)

func TestEmojiAliasRankingInTUI(t *testing.T) {
	lib, err := emoji.Load(map[string][]string{"😀": {"自定义别名xyz"}})
	if err != nil {
		t.Fatal(err)
	}
	m := &Model{emojiLib: lib}
	m.buildEmojiCandidates()
	if len(m.emojiCands) == 0 {
		t.Fatal("no emoji candidates built")
	}
	m.mode = ModeEmoji
	m.query = "感动"
	m.recomputeRanked()
	if len(m.results) == 0 || !strings.Contains(m.results[0].Title, "🥹") {
		t.Fatalf("query 感动 first = %v, want 🥹", firstResultTitle(m.results))
	}
	m.query = "自定义别名xyz"
	m.recomputeRanked()
	if len(m.results) == 0 || !strings.Contains(m.results[0].Title, "😀") {
		t.Fatalf("custom alias first = %v, want 😀", firstResultTitle(m.results))
	}
}

func firstResultTitle(list []Candidate) string {
	if len(list) == 0 {
		return ""
	}
	return list[0].Title
}

func TestPickerUsesAppUsage(t *testing.T) {
	now := time.Now()
	m := &Model{
		apps: []apps.App{
			{Path: "/Applications/Alpha.app", Name: "Alpha", DisplayName: "Alpha", Names: []string{"Alpha"}},
			{Path: "/Applications/Beta.app", Name: "Beta", DisplayName: "Beta", Names: []string{"Beta"}},
		},
		usage: map[string]store.Usage{
			"app:/Applications/Beta.app": {Count: 2, LastUsedAt: now},
		},
		nowFn:  func() time.Time { return now },
		picker: &pickerState{},
	}
	m.updatePicker()
	if len(m.picker.Apps) != 2 || m.picker.Apps[0].Name != "Beta" {
		t.Fatalf("picker order = %+v, want Beta first by usage", m.picker.Apps)
	}
}

func TestRunActionReranksAndKeepsSelection(t *testing.T) {
	now := time.Now()
	m := &Model{
		nowFn: func() time.Time { return now },
		usage: map[string]store.Usage{},
		candidates: []Candidate{
			{Key: "app:a", Title: "Alpha", Texts: []string{"Alpha"}, Weight: 1, Order: 0},
			{Key: "app:b", Title: "Beta", Texts: []string{"Beta"}, Weight: 1, Order: 1},
		},
	}
	m.mode = ModeRoot
	m.recomputeRanked()
	m.selected = 1
	_ = m.runActionNow("app:b", Action{Track: true})
	if len(m.results) != 2 || m.results[0].Key != "app:b" {
		t.Fatalf("results after action = %+v, want app:b first", m.results)
	}
	if m.selected != 0 {
		t.Fatalf("selected = %d, want 0 to follow app:b", m.selected)
	}
}

func TestOpenFileWithBumpsAppUsage(t *testing.T) {
	now := time.Now()
	m := &Model{
		nowFn: func() time.Time { return now },
		usage: map[string]store.Usage{},
	}
	_ = m.runOpenFileWith(files.File{Path: "/tmp/a.txt"}, apps.App{Path: "/Applications/Beta.app"})
	if got := m.usage["app:/Applications/Beta.app"].Count; got != 1 {
		t.Fatalf("usage count = %d, want 1", got)
	}
}
