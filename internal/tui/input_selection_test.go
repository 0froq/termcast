package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/0froq/termcast/internal/config"
	"github.com/0froq/termcast/internal/store"
)

func newSelectionTestModel(t *testing.T) *Model {
	t.Helper()
	m := &Model{
		cfg:       config.Default(),
		width:     100,
		height:    30,
		input:     newInput(""),
		mode:      ModeRoot,
		usage:     map[string]store.Usage{},
		favorites: map[string]bool{},
		nowFn:     time.Now,
	}
	m.input.Focus()
	return m
}

func focusWithQuery(t *testing.T, m *Model, query string) {
	t.Helper()
	m.input.SetValue(query)
	m.onInputChanged()
	_, _ = m.Update(tea.BlurMsg{})
	_, _ = m.Update(tea.FocusMsg{})
}

func TestFocusSelectsExistingInputAndTypingReplaces(t *testing.T) {
	m := newSelectionTestModel(t)
	focusWithQuery(t, m, "ghfs")
	if !m.inputSelected {
		t.Fatal("inputSelected = false after focus with existing query, want true")
	}

	_, _ = m.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
	if m.input.Value() != "x" || m.query != "x" {
		t.Fatalf("after typing value=%q query=%q, want x", m.input.Value(), m.query)
	}
	if m.inputSelected {
		t.Fatal("inputSelected = true after typing, want false")
	}
}

func TestArrowDeselectsAndNavigates(t *testing.T) {
	m := newSelectionTestModel(t)
	focusWithQuery(t, m, "ghfs")

	_, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	if m.inputSelected {
		t.Fatal("inputSelected = true after left arrow, want false")
	}
	if m.input.Value() != "ghfs" || m.input.Position() != 3 {
		t.Fatalf("after left value=%q pos=%d, want ghfs at 3", m.input.Value(), m.input.Position())
	}

	_, _ = m.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
	if m.input.Value() != "ghfxs" {
		t.Fatalf("after typing at cursor value=%q, want ghfxs", m.input.Value())
	}
}

func TestBlurWithEmptyInputDoesNotSelect(t *testing.T) {
	m := newSelectionTestModel(t)
	_, _ = m.Update(tea.BlurMsg{})
	_, _ = m.Update(tea.FocusMsg{})
	if m.inputSelected {
		t.Fatal("inputSelected = true for empty input, want false")
	}
	_, _ = m.Update(tea.KeyPressMsg{Code: 'a', Text: "a"})
	if m.input.Value() != "a" {
		t.Fatalf("value = %q, want a", m.input.Value())
	}
}

func TestBackspaceClearsSelectedInput(t *testing.T) {
	m := newSelectionTestModel(t)
	focusWithQuery(t, m, "ghfs")
	_, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	if m.input.Value() != "" || m.inputSelected {
		t.Fatalf("after backspace value=%q selected=%v, want empty and deselected", m.input.Value(), m.inputSelected)
	}
}

func TestPasteReplacesSelectedInput(t *testing.T) {
	m := newSelectionTestModel(t)
	focusWithQuery(t, m, "ghfs")
	_, _ = m.Update(tea.PasteMsg{Content: "new"})
	if m.input.Value() != "new" || m.inputSelected {
		t.Fatalf("after paste value=%q selected=%v, want new and deselected", m.input.Value(), m.inputSelected)
	}
}

func TestRenderSelectedInputHighlightsWholeValue(t *testing.T) {
	m := newSelectionTestModel(t)
	m.input.SetValue("ghfs")
	view, cursorCol := renderSelectedInput(m.input)
	if !strings.Contains(view, "ghfs") {
		t.Fatalf("selected view = %q, want ghfs", view)
	}
	if cursorCol != 4 {
		t.Fatalf("cursorCol = %d, want 4", cursorCol)
	}
}
