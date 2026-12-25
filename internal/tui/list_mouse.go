package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

const (
	listWheelStep    = 3
	doubleClickDelay = 400 * time.Millisecond
)

func (m *Model) listMouseEnabled() bool {
	if m.mode == ModeShell {
		return false
	}
	if m.confirm != nil || m.prompt != nil || m.picker != nil || m.output != nil || m.actionPanel {
		return false
	}
	return true
}

func (m *Model) listWindowRows(maxRows int) (int, int) {
	if len(m.results) == 0 || maxRows <= 0 {
		return 0, 0
	}
	window := maxInt(1, maxRows)
	if window > len(m.results) {
		window = len(m.results)
	}
	start := m.selected - window/2
	if start < 0 {
		start = 0
	}
	if start+window > len(m.results) {
		start = len(m.results) - window
		if start < 0 {
			start = 0
		}
	}
	return start, minInt(len(m.results), start+window)
}

func (m *Model) listRowAt(x, y int) (int, bool) {
	if !m.listMouseEnabled() || len(m.results) == 0 {
		return 0, false
	}
	w, h := m.viewSize()
	inputH := shellInputBoxHeight
	if m.inline {
		inputH = 1
	}
	if y < inputH {
		return 0, false
	}
	bodyH := maxInt(3, h-inputH-1)
	row := y - inputH
	if row < 0 || row >= bodyH {
		return 0, false
	}
	if w >= 96 {
		leftW := maxInt(34, w*57/100)
		if leftW > w-24 {
			leftW = maxInt(20, w-24)
		}
		if x < 0 || x >= leftW {
			return 0, false
		}
		start, end := m.listWindowRows(bodyH)
		idx := start + row
		if idx < 0 || idx >= end {
			return 0, false
		}
		return idx, true
	}
	previewH := maxInt(2, bodyH*42/100)
	if previewH > bodyH-2 {
		previewH = maxInt(1, bodyH-2)
	}
	listH := maxInt(1, bodyH-previewH-1)
	if row >= listH {
		return 0, false
	}
	start, end := m.listWindowRows(listH)
	idx := start + row
	if idx < 0 || idx >= end {
		return 0, false
	}
	return idx, true
}

func (m *Model) handleListMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if !m.listMouseEnabled() {
		return m, nil
	}
	mouse := msg.Mouse()
	switch msg.(type) {
	case tea.MouseWheelMsg:
		step := 0
		switch mouse.Button {
		case tea.MouseWheelUp:
			step = -listWheelStep
		case tea.MouseWheelDown:
			step = listWheelStep
		default:
			return m, nil
		}
		before := m.selected
		m.moveSelection(step)
		if m.selected == before {
			return m, nil
		}
		m.lastListClickKey = ""
		m.lastListClickAt = time.Time{}
		return m, tea.Batch(m.maybeRequestPluginPreview(), m.maybeRequestOGPreview())

	case tea.MouseClickMsg:
		if mouse.Button != tea.MouseLeft {
			return m, nil
		}
		idx, ok := m.listRowAt(mouse.X, mouse.Y)
		if !ok {
			m.lastListClickKey = ""
			m.lastListClickAt = time.Time{}
			return m, nil
		}
		cand := m.results[idx]
		now := time.Now()
		if m.nowFn != nil {
			now = m.now()
		}
		double := m.lastListClickKey == cand.Key &&
			!m.lastListClickAt.IsZero() &&
			!now.Before(m.lastListClickAt) &&
			now.Sub(m.lastListClickAt) <= doubleClickDelay
		m.selected = idx
		if double {
			m.lastListClickKey = ""
			m.lastListClickAt = time.Time{}
			return m, m.activateSelected()
		}
		m.lastListClickKey = cand.Key
		m.lastListClickAt = now
		return m, tea.Batch(m.maybeRequestPluginPreview(), m.maybeRequestOGPreview())
	default:
		return m, nil
	}
}
