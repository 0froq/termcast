package tui

import (
	tea "charm.land/bubbletea/v2"
)

// mainInputActive reports whether key presses edit the main launcher input.
func (m *Model) mainInputActive() bool {
	return m.mode != ModeShell && m.confirm == nil && m.prompt == nil && m.picker == nil && m.output == nil && !m.actionPanel
}

// rememberInputSelection runs on blur and remembers whether the next focus
// should select the existing query like Raycast.
func (m *Model) rememberInputSelection() {
	m.selectOnFocus = m.mainInputActive() && m.input.Value() != ""
}

// applyFocusSelection selects the existing query when the window regains
// focus after being left with content in the input.
func (m *Model) applyFocusSelection() {
	if m.selectOnFocus && m.mainInputActive() && m.input.Value() != "" {
		m.inputSelected = true
	}
	m.selectOnFocus = false
}

// handleSelectedInputKey handles a key press while the main input is selected.
// It returns handled=true when the key was fully consumed. Returning false
// lets the normal key path run, which is how typing replaces the selection and
// how navigation keys move the cursor after deselecting.
func (m *Model) handleSelectedInputKey(msg tea.KeyPressMsg) (handled bool, cmd tea.Cmd) {
	if !m.inputSelected {
		return false, nil
	}
	key := msg.String()
	switch key {
	case "left", "right", "home", "end",
		"ctrl+a", "ctrl+e", "ctrl+b", "ctrl+f",
		"alt+left", "alt+right", "ctrl+left", "ctrl+right",
		"alt+b", "alt+f":
		m.inputSelected = false
		return false, nil
	case "backspace", "delete", "ctrl+u", "ctrl+k", "ctrl+w",
		"alt+backspace", "alt+delete", "ctrl+delete", "ctrl+backspace":
		m.inputSelected = false
		m.input.SetValue("")
		m.input.SetCursor(0)
		return true, m.onInputChanged()
	}
	if msg.Text != "" && msg.Mod&(tea.ModCtrl|tea.ModAlt) == 0 {
		// Typing replaces the selected query.
		m.inputSelected = false
		m.input.SetValue("")
		m.input.SetCursor(0)
		return false, nil
	}
	return false, nil
}
