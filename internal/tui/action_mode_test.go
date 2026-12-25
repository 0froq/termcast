package tui

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/0froq/termcast/internal/config"
	"github.com/0froq/termcast/internal/store"
)

func newActionTestModel(t *testing.T, lodyActions []Action) *Model {
	t.Helper()
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	m := &Model{
		cfg:       config.Default(),
		width:     100,
		height:    30,
		nowFn:     func() time.Time { return now },
		usage:     map[string]store.Usage{},
		favorites: map[string]bool{},
		input:     newInput(""),
		mode:      ModeRoot,
	}
	m.input.Focus()
	m.appCandidates = []Candidate{
		{
			Key:      "app:/Applications/Lody.app",
			Title:    "Lody",
			Subtitle: "App",
			Texts:    []string{"Lody"},
			Weight:   1,
			Actions:  lodyActions,
		},
		{
			Key:      "app:/Applications/Plain.app",
			Title:    "Plain",
			Subtitle: "App",
			Texts:    []string{"Plain"},
			Weight:   1,
		},
	}
	m.rebuildCandidates()
	m.recomputeRanked()
	return m
}

func TestActionIDRemovesSpacesAndPunctuation(t *testing.T) {
	cases := map[string]string{
		"Quit":             "quit",
		"Force Quit":       "forcequit",
		"Reveal in Finder": "revealinfinder",
		"Open With…":       "openwith",
		"Filter: All":      "filterall",
	}
	for label, want := range cases {
		if got := actionID(label); got != want {
			t.Errorf("actionID(%q) = %q, want %q", label, got, want)
		}
	}
}

func TestDotEntersActionModeOnExactMatch(t *testing.T) {
	m := newActionTestModel(t, []Action{{Label: "Open"}, {Label: "Quit"}})
	m.input.SetValue("lody")
	m.onInputChanged()
	m.input.SetValue("lody.")
	m.onInputChanged()
	if !m.actionMode {
		t.Fatal("typing . after an exact match did not enter action mode")
	}
	if m.actionOwner.Key != "app:/Applications/Lody.app" {
		t.Fatalf("action owner = %q, want Lody", m.actionOwner.Key)
	}
	if got := m.activePrefix(); got != "Lody." {
		t.Fatalf("active prefix = %q, want Lody. badge", got)
	}
	if m.input.Value() != "" {
		t.Fatalf("input after dot = %q, want empty suffix", m.input.Value())
	}
	if m.input.Placeholder != "Search actions…" {
		t.Fatalf("placeholder = %q, want Search actions…", m.input.Placeholder)
	}
	if got := resultTitles(m.results); len(got) != 2 || got[0] != "open" || got[1] != "quit" {
		t.Fatalf("action list = %v, want [open quit]", got)
	}
}

func TestDotNeedsExactMatchAndActions(t *testing.T) {
	m := newActionTestModel(t, []Action{{Label: "Open"}})
	m.input.SetValue("lod")
	m.onInputChanged()
	m.input.SetValue("lod.")
	m.onInputChanged()
	if m.actionMode {
		t.Fatal("partial match entered action mode")
	}

	m.input.SetValue("plain")
	m.onInputChanged()
	m.input.SetValue("plain.")
	m.onInputChanged()
	if m.actionMode {
		t.Fatal("item without actions entered action mode")
	}
}

func TestActionModeFiltersAndRunsAction(t *testing.T) {
	openRan, quitRan := false, false
	m := newActionTestModel(t, []Action{
		{Label: "Open", Track: true, Run: func(*Model) tea.Cmd {
			openRan = true
			return nil
		}},
		{Label: "Quit", Track: true, Run: func(*Model) tea.Cmd {
			quitRan = true
			return nil
		}},
	})
	m.input.SetValue("lody")
	m.onInputChanged()
	m.Update(tea.KeyPressMsg{Code: '.', Text: "."})
	if !m.actionMode {
		t.Fatalf("dot key input = %q mode action=%v, want action mode", m.input.Value(), m.actionMode)
	}
	m.input.SetValue("quit")
	m.onInputChanged()
	if got := resultTitles(m.results); len(got) != 1 || got[0] != "quit" {
		t.Fatalf("filtered actions = %v, want [quit]", got)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if !quitRan || openRan {
		t.Fatalf("ran open=%v quit=%v, want quit only", openRan, quitRan)
	}
	if m.actionMode {
		t.Fatal("action mode should close after running an action")
	}
	if m.input.Value() != "lody" {
		t.Fatalf("input after action = %q, want lody", m.input.Value())
	}
	if u := m.usage["app:/Applications/Lody.app"]; u.Count != 1 {
		t.Fatalf("owner usage count = %d, want 1", u.Count)
	}
}

func TestActionModeBackspaceAndEscLeave(t *testing.T) {
	m := newActionTestModel(t, []Action{{Label: "Quit"}})
	m.input.SetValue("lody")
	m.input.CursorEnd()
	m.onInputChanged()
	m.Update(tea.KeyPressMsg{Code: '.', Text: "."})
	if !m.actionMode || m.input.Value() != "" {
		t.Fatalf("expected action mode with empty suffix, action=%v input=%q", m.actionMode, m.input.Value())
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	if m.actionMode {
		t.Fatal("backspace on empty suffix did not leave action mode")
	}
	if m.input.Value() != "lody" || m.query != "lody" {
		t.Fatalf("after backspace input=%q query=%q, want lody", m.input.Value(), m.query)
	}
	if len(m.results) == 0 || m.results[0].Key != "app:/Applications/Lody.app" {
		t.Fatalf("root results after backspace = %v, want Lody restored", resultKeys(m.results))
	}

	m.Update(tea.KeyPressMsg{Code: '.', Text: "."})
	if !m.actionMode {
		t.Fatal("expected action mode again")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.actionMode || m.mode != ModeRoot || m.input.Value() != "" {
		t.Fatalf("after Esc action=%v mode=%v input=%q, want root empty", m.actionMode, m.mode, m.input.Value())
	}
}

func TestActionModeWorksInPrefixMode(t *testing.T) {
	quitRan := false
	m := newActionTestModel(t, []Action{
		{Label: "Quit", Run: func(*Model) tea.Cmd {
			quitRan = true
			return nil
		}},
	})
	m.enterMode(ModeApps, "")
	m.input.SetValue("lody")
	m.onInputChanged()
	m.input.SetValue("lody.quit")
	m.onInputChanged()
	if !m.actionMode || m.mode != ModeApps {
		t.Fatalf("mode=%v action=%v, want ModeApps with action mode", m.mode, m.actionMode)
	}
	if got := resultTitles(m.results); len(got) != 1 || got[0] != "quit" {
		t.Fatalf("actions = %v, want [quit]", got)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if !quitRan {
		t.Fatal("quit action did not run from prefix mode")
	}
	if m.mode != ModeApps || m.actionMode {
		t.Fatalf("after action mode=%v action=%v, want ModeApps base mode", m.mode, m.actionMode)
	}
}

func TestActionModeCompactsSpacesAndShowsCanonicalTitle(t *testing.T) {
	m := newActionTestModel(t, nil)
	m.appCandidates = []Candidate{{
		Key:      "app:/Applications/GrokBot.app",
		Title:    "Grok Bot",
		Subtitle: "App",
		Texts:    []string{"Grok Bot"},
		Weight:   1,
		Actions:  []Action{{Label: "Quit"}},
	}}
	m.rebuildCandidates()
	m.recomputeRanked()

	m.input.SetValue("grokbot")
	m.onInputChanged()
	m.input.SetValue("grokbot.")
	m.onInputChanged()
	if !m.actionMode {
		t.Fatal("compact name grokbot. did not enter action mode")
	}
	if got := m.activePrefix(); got != "Grok Bot." {
		t.Fatalf("active prefix = %q, want Grok Bot.", got)
	}
	if m.input.Value() != "" {
		t.Fatalf("input after trigger = %q, want empty suffix", m.input.Value())
	}
	if got := resultTitles(m.results); len(got) != 1 || got[0] != "quit" {
		t.Fatalf("actions = %v, want [quit]", got)
	}

	m2 := newActionTestModel(t, nil)
	m2.appCandidates = []Candidate{{
		Key:     "app:/Applications/GrokBot.app",
		Title:   "Grok Bot",
		Texts:   []string{"Grok Bot"},
		Weight:  1,
		Actions: []Action{{Label: "Quit"}},
	}}
	m2.rebuildCandidates()
	m2.recomputeRanked()
	m2.input.SetValue("grokbot.quit")
	m2.onInputChanged()
	if !m2.actionMode || m2.activePrefix() != "Grok Bot." || m2.input.Value() != "quit" {
		t.Fatalf("pasted grokbot.quit: action=%v prefix=%q input=%q", m2.actionMode, m2.activePrefix(), m2.input.Value())
	}
	if got := resultTitles(m2.results); len(got) != 1 || got[0] != "quit" {
		t.Fatalf("actions = %v, want [quit]", got)
	}
}
