package tui

import (
	"fmt"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/0froq/termcast/internal/config"
	"github.com/0froq/termcast/internal/store"
)

func newListMouseTestModel(t *testing.T, ran *bool) *Model {
	t.Helper()
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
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
	for i := 0; i < 12; i++ {
		actions := []Action(nil)
		if i == 2 {
			actions = []Action{{
				Label: "Run",
				Run: func(*Model) tea.Cmd {
					*ran = true
					return nil
				},
			}}
		}
		m.results = append(m.results, Candidate{
			Key:     fmt.Sprintf("app:/Applications/App%d.app", i),
			Title:   fmt.Sprintf("App%d", i),
			Texts:   []string{fmt.Sprintf("App%d", i)},
			Actions: actions,
		})
	}
	return m
}

func TestRootListClickSelectsAndDoubleClickRuns(t *testing.T) {
	ran := false
	m := newListMouseTestModel(t, &ran)
	if got := m.View().MouseMode; got != tea.MouseModeCellMotion {
		t.Fatalf("root list mouse mode = %v, want MouseModeCellMotion", got)
	}
	if got := m.View().MouseMode; got != tea.MouseModeCellMotion {
		t.Fatalf("root view mouse mode = %v, want MouseModeCellMotion", got)
	}

	_, _ = m.Update(tea.MouseClickMsg{X: 5, Y: 5, Button: tea.MouseLeft})
	if m.selected != 2 || ran {
		t.Fatalf("first click selected=%d ran=%v, want 2 and not run", m.selected, ran)
	}

	_, _ = m.Update(tea.MouseClickMsg{X: 5, Y: 5, Button: tea.MouseLeft})
	if !ran {
		t.Fatal("second click on same row did not run the candidate")
	}

	ran = false
	m.selected = 0
	_, _ = m.Update(tea.MouseClickMsg{X: 95, Y: 5, Button: tea.MouseLeft})
	if m.selected != 0 {
		t.Fatalf("click in preview pane selected=%d, want 0", m.selected)
	}
	_, _ = m.Update(tea.MouseClickMsg{X: 5, Y: 1, Button: tea.MouseLeft})
	if m.selected != 0 {
		t.Fatalf("click in input box selected=%d, want 0", m.selected)
	}
}

func TestRootListWheelMovesSelection(t *testing.T) {
	ran := false
	m := newListMouseTestModel(t, &ran)
	m.selected = 2
	_, _ = m.Update(tea.MouseWheelMsg{X: 5, Y: 5, Button: tea.MouseWheelDown})
	if m.selected != 2+listWheelStep {
		t.Fatalf("selected after wheel down = %d, want %d", m.selected, 2+listWheelStep)
	}
	_, _ = m.Update(tea.MouseWheelMsg{X: 5, Y: 5, Button: tea.MouseWheelUp})
	if m.selected != 2 {
		t.Fatalf("selected after wheel up = %d, want 2", m.selected)
	}
	m.selected = len(m.results) - 1
	_, _ = m.Update(tea.MouseWheelMsg{X: 5, Y: 5, Button: tea.MouseWheelDown})
	if m.selected != len(m.results)-1 {
		t.Fatalf("selected after bottom wheel down = %d, want clamp %d", m.selected, len(m.results)-1)
	}
}
