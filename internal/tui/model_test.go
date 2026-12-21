package tui

import (
	"strings"
	"testing"

	"github.com/0froq/termcast/internal/emoji"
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
