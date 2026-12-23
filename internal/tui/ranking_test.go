package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/0froq/termcast/internal/apps"
	"github.com/0froq/termcast/internal/config"
	"github.com/0froq/termcast/internal/store"
)

func rankingTestModel(cfg config.Config, cwd string) *Model {
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	return &Model{
		cfg:       cfg,
		cwd:       cwd,
		nowFn:     func() time.Time { return now },
		usage:     map[string]store.Usage{},
		favorites: map[string]bool{},
		mode:      ModeRoot,
	}
}

func TestConfiguredAliasesMatchAndKeepDisplayedTitle(t *testing.T) {
	cfg := config.Default()
	cfg.Aliases = map[string][]string{
		"bundle:com.mitchellh.ghostty":        {"terminal", "shell"},
		"app:/Applications/Ghostty.app":       {"terminal"},
		"script:/tmp/termcast-scripts/deploy": {"ship", "release"},
		"app:/Applications/Notes.app":         {"notes"},
	}
	m := rankingTestModel(cfg, "")
	m.candidates = []Candidate{
		{
			Key: "app:/Applications/Ghostty.app", Title: "Ghostty",
			Texts: []string{"Ghostty", "/Applications/Ghostty.app"}, BundleID: "com.mitchellh.ghostty",
			Weight: 1, Order: 0,
		},
		{
			Key: "script:/tmp/termcast-scripts/deploy", Title: "Deploy",
			Texts:  []string{"Deploy", "/tmp/termcast-scripts/deploy"},
			Weight: 0.9, Order: 1,
		},
	}

	m.query = "terminal"
	m.recomputeRanked()
	if len(m.results) != 1 || m.results[0].Key != "app:/Applications/Ghostty.app" {
		t.Fatalf("query terminal results = %+v, want Ghostty via bundle alias", m.results)
	}
	if m.results[0].Title != "Ghostty" {
		t.Fatalf("title = %q, want unchanged Ghostty", m.results[0].Title)
	}
	if !strings.Contains(m.results[0].Preview, "Search aliases: terminal, shell") {
		t.Errorf("preview = %q, want deduped aliases in preview", m.results[0].Preview)
	}

	m.query = "ship"
	m.recomputeRanked()
	if len(m.results) != 1 || m.results[0].Key != "script:/tmp/termcast-scripts/deploy" {
		t.Fatalf("query ship results = %+v, want script via exact candidate key alias", m.results)
	}
	if m.results[0].Title != "Deploy" {
		t.Fatalf("script title = %q, want unchanged Deploy", m.results[0].Title)
	}
}

func TestContextRankingUsesCwdAndWorktreeRepoName(t *testing.T) {
	root := t.TempDir()
	mainRepo := filepath.Join(root, "repos", "termcast")
	if err := os.MkdirAll(filepath.Join(mainRepo, ".git", "worktrees", "wt"), 0o755); err != nil {
		t.Fatal(err)
	}
	worktree := filepath.Join(root, "worktrees", "wt")
	src := filepath.Join(worktree, "src")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	gitFile := "gitdir: " + filepath.Join(mainRepo, ".git", "worktrees", "wt") + "\n"
	if err := os.WriteFile(filepath.Join(worktree, ".git"), []byte(gitFile), 0o644); err != nil {
		t.Fatal(err)
	}

	names := contextNames(src)
	if !containsString(names, "src") || !containsString(names, "termcast") {
		t.Fatalf("contextNames(%s) = %v, want src and worktree repo termcast", src, names)
	}

	cfg := config.Default()
	m := rankingTestModel(cfg, src)
	m.candidates = []Candidate{
		{Key: "app:/Applications/Notes.app", Title: "Notes", Texts: []string{"Notes"}, Weight: 1, Order: 0},
		{Key: "app:/Applications/Termcast.app", Title: "Termcast", Texts: []string{"Termcast"}, Weight: 1, Order: 1},
		{Key: "script:/Users/me/.config/termcast/scripts/deploy", Title: "Deploy", Texts: []string{"Deploy", "/Users/me/.config/termcast/scripts/deploy"}, Weight: 0.9, Order: 2},
		{Key: "clip:1", Title: "Termcast notes", Texts: []string{"termcast"}, Weight: 1, Order: 3},
		{Key: "file:/Users/me/code/termcast/README.md", Title: "README.md", Texts: []string{"README.md", "/Users/me/code/termcast/README.md"}, Weight: 1, Order: 4},
	}
	m.query = ""
	m.recomputeRanked()
	if len(m.results) != 5 {
		t.Fatalf("results = %+v, want all five candidates", m.results)
	}
	wantFirst := []string{
		"app:/Applications/Termcast.app",
		"file:/Users/me/code/termcast/README.md",
		"script:/Users/me/.config/termcast/scripts/deploy",
	}
	for i, key := range wantFirst {
		if m.results[i].Key != key {
			t.Fatalf("result %d = %q, want %q (all: %v)", i, m.results[i].Key, key, resultKeys(m.results))
		}
		if !strings.Contains(m.results[i].Preview, `Context boost: +10 (matches "termcast")`) {
			t.Errorf("preview for %s = %q, want context explanation", key, m.results[i].Preview)
		}
	}
	for _, c := range m.results {
		if c.Key == "clip:1" && strings.Contains(c.Preview, "Context boost") {
			t.Errorf("clipboard candidate should not receive context boost: %q", c.Preview)
		}
	}

	cfg.Ranking.Context = false
	disabled := rankingTestModel(cfg, src)
	disabled.candidates = append([]Candidate(nil), m.candidates...)
	disabled.query = ""
	disabled.recomputeRanked()
	if disabled.results[0].Key != "app:/Applications/Notes.app" {
		t.Fatalf("context disabled first = %q, want Notes by order", disabled.results[0].Key)
	}
	for _, c := range disabled.results {
		if strings.Contains(c.Preview, "Context boost") {
			t.Errorf("context disabled preview still explained boost: %q", c.Preview)
		}
	}
}

func TestContextTermUsesWordBoundaries(t *testing.T) {
	if !containsContextTerm("/Users/me/code/termcast/internal", "termcast") {
		t.Error("path segment should match termcast")
	}
	if !containsContextTerm("Termcast Dev", "termcast") {
		t.Error("case-insensitive word should match")
	}
	if containsContextTerm("Google", "go") {
		t.Error("go should not match inside Google")
	}
	if !containsContextTerm("项目/termcast/docs", "termcast") {
		t.Error("path with CJK prefix should match termcast at boundary")
	}
}

func TestPickerUsesConfiguredAppAliases(t *testing.T) {
	cfg := config.Default()
	cfg.Aliases = map[string][]string{
		"bundle:com.example.Beta": {"spreadsheet"},
	}
	m := rankingTestModel(cfg, "")
	m.apps = []apps.App{
		{Path: "/Applications/Alpha.app", Name: "Alpha", DisplayName: "Alpha", Names: []string{"Alpha"}},
		{Path: "/Applications/Beta.app", Name: "Beta", DisplayName: "Beta", BundleID: "com.example.Beta", Names: []string{"Beta"}},
	}
	m.favorites = map[string]bool{}
	m.picker = &pickerState{}
	m.picker.Input = newInput("")
	m.picker.Input.SetValue("spreadsheet")
	m.updatePicker()
	if len(m.picker.Apps) != 1 || m.picker.Apps[0].Name != "Beta" {
		t.Fatalf("picker apps = %+v, want Beta via alias", m.picker.Apps)
	}
}

func containsString(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

func resultKeys(list []Candidate) []string {
	out := make([]string, 0, len(list))
	for _, c := range list {
		out = append(out, c.Key)
	}
	return out
}
