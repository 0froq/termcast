package tui

import (
	"fmt"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
)

func actionID(label string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(label) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func compactActionToken(value string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(value) {
		if !unicode.IsSpace(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func (m *Model) actionCandidates() []Candidate {
	owner := m.actionOwner
	out := make([]Candidate, 0, len(owner.Actions))
	for i, a := range owner.Actions {
		id := actionID(a.Label)
		if id == "" {
			id = fmt.Sprintf("action%d", i+1)
		}
		action := a
		out = append(out, Candidate{
			Key:      fmt.Sprintf("action:%s:%d", owner.Key, i),
			Title:    id,
			Subtitle: action.Label,
			Preview:  fmt.Sprintf("Action: %s\nItem: %s", action.Label, owner.Title),
			Texts:    []string{id, action.Label},
			Weight:   1,
			Order:    i,
			Actions:  []Action{action},
		})
	}
	return out
}

func (m *Model) candidateMatchesExact(c Candidate, query string) bool {
	q := compactActionToken(query)
	if q == "" {
		return false
	}
	eq := func(value string) bool {
		return compactActionToken(value) == q
	}
	if eq(c.Title) || (c.BundleID != "" && eq(c.BundleID)) {
		return true
	}
	for _, text := range c.Texts {
		if eq(text) {
			return true
		}
	}
	for _, alias := range m.aliasesFor(c) {
		if eq(alias) {
			return true
		}
	}
	return false
}

func (m *Model) findExactActionOwner(query string) (Candidate, bool) {
	if c, ok := m.selectedCandidate(); ok && len(c.Actions) > 0 && m.candidateMatchesExact(c, query) {
		return c, true
	}
	for _, c := range m.results {
		if len(c.Actions) > 0 && m.candidateMatchesExact(c, query) {
			return c, true
		}
	}
	for _, c := range m.candidates {
		if len(c.Actions) > 0 && m.candidateMatchesExact(c, query) {
			return c, true
		}
	}
	return Candidate{}, false
}

func (m *Model) matchActionQuery(value string) (Candidate, int, bool) {
	for i := len(value) - 1; i >= 0; i-- {
		if value[i] != '.' {
			continue
		}
		ownerQuery := strings.TrimSpace(value[:i])
		if ownerQuery == "" {
			continue
		}
		if c, ok := m.findExactActionOwner(ownerQuery); ok {
			return c, i, true
		}
	}
	return Candidate{}, 0, false
}

func (m *Model) resetActionMode() {
	m.actionMode = false
	m.actionOwner = Candidate{}
	m.actionOwnerText = ""
}

func (m *Model) enterActionMode(owner Candidate, dot int, value string) {
	suffix := strings.TrimSpace(value[dot+1:])
	m.actionMode = true
	m.actionOwner = owner
	m.actionOwnerText = strings.TrimSpace(value[:dot])
	m.actionPanel = false
	m.selected = 0
	m.statusErr = ""
	m.statusInfo = ""
	m.query = compactActionToken(suffix)
	m.input.Placeholder = "Search actions…"
	m.input.SetValue(suffix)
	m.input.CursorEnd()
	m.rebuildCandidates()
	m.recomputeRanked()
}

func (m *Model) leaveActionModeToOwner() {
	ownerText := m.actionOwnerText
	m.resetActionMode()
	m.input.Placeholder = m.placeholderFor(m.mode)
	m.input.SetValue(ownerText)
	m.input.CursorEnd()
	m.query = strings.TrimSpace(ownerText)
	m.selected = 0
	m.statusErr = ""
	m.statusInfo = ""
	m.rebuildCandidates()
	m.recomputeRanked()
}

func (m *Model) executeActionModeSelected() tea.Cmd {
	cand, ok := m.selectedCandidate()
	if !ok || len(cand.Actions) == 0 {
		return nil
	}
	ownerKey := m.actionOwner.Key
	action := cand.Actions[0]
	m.leaveActionModeToOwner()
	return m.executeAction(ownerKey, action)
}
