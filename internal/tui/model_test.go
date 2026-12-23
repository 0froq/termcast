package tui

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/0froq/termcast/internal/apps"
	"github.com/0froq/termcast/internal/config"
	"github.com/0froq/termcast/internal/emoji"
	"github.com/0froq/termcast/internal/executil"
	"github.com/0froq/termcast/internal/files"
	"github.com/0froq/termcast/internal/integrations"
	"github.com/0froq/termcast/internal/store"
	"github.com/0froq/termcast/internal/syscmd"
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

func TestPrefixMatchingIsCaseInsensitive(t *testing.T) {
	m := &Model{cfg: config.Default()}
	mode, rest, ok := m.matchPrefix("CLIP hello")
	if !ok || mode != ModeClipboard || rest != "hello" {
		t.Fatalf("matchPrefix(CLIP hello) = %v, %q, %v; want clipboard, hello, true", mode, rest, ok)
	}
	if _, _, ok := m.matchPrefix("clipboard"); ok {
		t.Fatal("prefix without trailing space must not match")
	}
}

func TestShortQueryIgnoresBundleID(t *testing.T) {
	m := &Model{
		nowFn: time.Now,
		usage: map[string]store.Usage{},
		apps: []apps.App{
			{
				Path: "/Applications/Delta.app", Name: "Delta", DisplayName: "Delta",
				BundleID: "com.zed-industries.delta", Names: []string{"Delta", "com.zed-industries.delta"},
			},
			{
				Path: "/Applications/ego lite.app", Name: "ego lite", DisplayName: "ego lite",
				BundleID: "com.citrolabs.ego.lite", Names: []string{"ego lite", "com.citrolabs.ego.lite"},
			},
		},
	}
	m.buildAppCandidates()
	m.mode = ModeApps
	m.query = "ci"
	m.refreshResults()
	if len(m.results) != 0 {
		t.Fatalf("query ci matched %d apps: %v, want none via bundle id", len(m.results), resultTitles(m.results))
	}
	m.query = "zed"
	m.refreshResults()
	if len(m.results) != 1 || m.results[0].Title != "Delta" {
		t.Fatalf("query zed matched %v, want Delta via bundle id", resultTitles(m.results))
	}
}

func resultTitles(list []Candidate) []string {
	out := make([]string, 0, len(list))
	for _, c := range list {
		out = append(out, c.Title)
	}
	return out
}

func TestLOCandidatesPrioritizeCurrentRepoAndShowDuplicateHosts(t *testing.T) {
	nuxt := "nuxt"
	owner := "0froq"
	m := &Model{loServers: []integrations.LoServer{
		{
			Port: 3000, Host: "127.0.0.1", Hosts: []string{"127.0.0.1"}, URL: "http://localhost:3000", PID: 101,
			Process: "node", Framework: &nuxt,
			Repo: &integrations.LoRepo{Name: "1000-observations", Owner: &owner},
		},
		{
			Port: 3000, Host: "::1", Hosts: []string{"::1"}, URL: "http://localhost:3000", PID: 202,
			Process: "node", Framework: &nuxt, IsCurrent: true,
			Repo: &integrations.LoRepo{Name: "xingzhu", Owner: &owner},
		},
	}}
	m.buildLOCandidates()
	if len(m.loCands) != 2 {
		t.Fatalf("lo candidates = %v, want two", resultTitles(m.loCands))
	}
	if !strings.Contains(m.loCands[0].Preview, "Repository: 0froq/xingzhu") {
		t.Fatalf("first candidate = %+v, want current xingzhu repo first", m.loCands[0])
	}
	if !strings.Contains(m.loCands[0].Title, "::1") || !strings.Contains(m.loCands[1].Title, "127.0.0.1") {
		t.Fatalf("duplicate port titles = %q, %q; want host labels", m.loCands[0].Title, m.loCands[1].Title)
	}
	if !strings.Contains(m.loCands[0].Preview, "Host: ::1") {
		t.Fatalf("preview missing host: %q", m.loCands[0].Preview)
	}
}

func TestRootListsPrefixViews(t *testing.T) {
	m := &Model{
		cfg:   config.Default(),
		nowFn: time.Now,
		usage: map[string]store.Usage{},
		mode:  ModeRoot,
		query: "clip",
	}
	m.rebuildCandidates()
	m.recomputeRanked()
	if len(m.results) == 0 || m.results[0].Key != "prefix:clip" {
		t.Fatalf("results = %v, want prefix:clip first", resultTitles(m.results))
	}
	if m.results[0].Title != "clip" || m.results[0].Subtitle != "Clipboard history" {
		t.Fatalf("clip candidate = %+v", m.results[0])
	}
	foundApp := false
	for _, c := range m.prefixCandidates() {
		if c.Key == "prefix:app" && c.Title == "app" {
			foundApp = true
		}
	}
	if !foundApp {
		t.Fatal("prefix:app missing from prefix candidates")
	}
	m.query = "c"
	m.recomputeRanked()
	for _, c := range m.results {
		if c.Key == "prefix:app" || c.Key == "prefix:sys" {
			t.Fatalf("query c matched unrelated prefix %q via description", c.Key)
		}
	}
}

func TestSysCommandsStayOpenUnlessSessionEnding(t *testing.T) {
	m := &Model{runner: executil.Func(func(ctx context.Context, name string, args ...string) ([]byte, error) {
		return nil, nil
	})}
	toggle, _ := syscmd.ByID("darkmode")
	msg := m.runSysCommand(toggle)()
	ad, ok := msg.(actionDoneMsg)
	if !ok || ad.err != nil || ad.quit || ad.info != "Toggle Appearance" {
		t.Fatalf("toggle message = %+v, want non-quitting success with title", msg)
	}
	lock, _ := syscmd.ByID("lock")
	msg = m.runSysCommand(lock)()
	ad, ok = msg.(actionDoneMsg)
	if !ok || ad.err != nil || !ad.quit || ad.info != "" {
		t.Fatalf("lock message = %+v, want quitting success", msg)
	}
}

func TestFilterActions(t *testing.T) {
	actions := []Action{{Label: "Open"}, {Label: "Reveal in Finder"}, {Label: "Pin to top"}}
	got := filterActions(actions, "finder")
	if len(got) != 1 || got[0].Label != "Reveal in Finder" {
		t.Fatalf("filterActions = %+v", got)
	}
	if got := filterActions(actions, "  "); len(got) != 3 {
		t.Fatalf("blank query should keep all actions, got %d", len(got))
	}
}

func TestToggleFavoritePersistsAndRanks(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	now := time.Now()
	m := &Model{
		store:     st,
		nowFn:     func() time.Time { return now },
		favorites: map[string]bool{},
		usage:     map[string]store.Usage{},
		candidates: []Candidate{
			{Key: "app:a", Title: "Alpha", Texts: []string{"Alpha"}, Weight: 1, Order: 0},
			{Key: "app:b", Title: "Beta", Texts: []string{"Beta"}, Weight: 1, Order: 1},
		},
	}
	m.mode = ModeRoot
	m.recomputeRanked()
	m.selected = 1
	m.toggleFavorite("app:b")
	m.recomputeRankedKeeping("app:b")
	if !m.favorites["app:b"] {
		t.Fatal("favorite was not recorded")
	}
	if len(m.results) != 2 || m.results[0].Key != "app:b" || m.selected != 0 {
		t.Fatalf("results = %+v selected = %d, want app:b first", m.results, m.selected)
	}
	got, err := st.ListFavorites()
	if err != nil || !got["app:b"] {
		t.Fatalf("store favorites = %v, %v", got, err)
	}
	m.toggleFavorite("app:b")
	if m.favorites["app:b"] {
		t.Fatal("unpin did not remove favorite")
	}
}

func TestOpenActionPanelAddsFavoriteAction(t *testing.T) {
	m := &Model{
		width:     100,
		favorites: map[string]bool{},
		results: []Candidate{{
			Key:     "app:a",
			Title:   "Alpha",
			Actions: []Action{{Label: "Open"}},
		}},
	}
	if cmd := m.openActionPanel(); cmd == nil {
		t.Fatal("openActionPanel should focus the action filter input")
	}
	if !m.actionPanel || len(m.actionCand.Actions) != 2 || m.actionCand.Actions[1].Label != "Pin to top" {
		t.Fatalf("action panel = %+v", m.actionCand.Actions)
	}
}
