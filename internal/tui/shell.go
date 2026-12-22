package tui

import (
	"errors"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// ShellRequest describes one refresh of the zsh inline panel.
type ShellRequest struct {
	Query     string
	Width     int
	Height    int
	Selection int
}

// ShellView is the rendered panel plus the clamped selection state.
type ShellView struct {
	Content   string
	Selection int
	Count     int
}

// ShellRunResult reports what happened when running the selected primary
// action from the zsh integration.
type ShellRunResult struct {
	Info        string
	Err         error
	Interactive bool
	Empty       bool
}

func newShellModel(opts Options, req ShellRequest) *Model {
	opts.Query = ""
	opts.Selection = 0
	m := New(opts)
	m.hideInput = true
	w, h := req.Width, req.Height
	if w < 20 {
		w = 20
	}
	if h < 6 {
		h = 6
	}
	if h > 20 {
		h = 20
	}
	m.width, m.height = w, h
	m.input.SetValue(req.Query)
	_ = m.onInputChanged()
	m.selected = req.Selection
	if m.selected >= len(m.results) {
		m.selected = len(m.results) - 1
	}
	if m.selected < 0 {
		m.selected = 0
	}
	return m
}

// RenderShellSnapshot renders the termcast panel for a zsh command line query
// without the input box.
func RenderShellSnapshot(opts Options, req ShellRequest) ShellView {
	m := newShellModel(opts, req)
	content, _ := m.viewContent()
	return ShellView{Content: ansi.Strip(content), Selection: m.selected, Count: len(m.results)}
}

// RunShellPrimary runs the primary action for the selected result without any
// interactive prompts. Callers fall back to the inline TUI when Interactive is
// true.
func RunShellPrimary(opts Options, req ShellRequest) ShellRunResult {
	m := newShellModel(opts, req)
	cand, ok := m.selectedCandidate()
	if !ok {
		return ShellRunResult{Empty: true}
	}
	if strings.HasPrefix(cand.Key, "script:") {
		return ShellRunResult{Interactive: true}
	}
	cmd := m.executeSelected()
	if m.confirm != nil || m.prompt != nil || m.picker != nil || m.output != nil || m.actionPanel {
		return ShellRunResult{Interactive: true}
	}
	if m.statusErr != "" {
		return ShellRunResult{Err: errors.New(m.statusErr)}
	}
	if cmd == nil {
		return ShellRunResult{Info: m.statusInfo}
	}
	msg := cmd()
	switch v := msg.(type) {
	case nil:
		if m.statusErr != "" {
			return ShellRunResult{Err: errors.New(m.statusErr)}
		}
		return ShellRunResult{Info: m.statusInfo}
	case tea.QuitMsg:
		return ShellRunResult{Info: m.statusInfo}
	case actionDoneMsg:
		if v.err != nil {
			return ShellRunResult{Err: v.err}
		}
		return ShellRunResult{Info: v.info}
	case scriptDoneMsg:
		if v.result.Err != nil {
			return ShellRunResult{Err: v.result.Err}
		}
		if v.result.ExitCode != 0 {
			msg := strings.TrimSpace(firstNonEmpty(v.result.Stderr, v.result.Stdout))
			if msg == "" {
				msg = "script exited with a non-zero status"
			}
			return ShellRunResult{Err: errors.New(msg)}
		}
		if v.script.Mode != "silent" {
			return ShellRunResult{Interactive: true}
		}
		return ShellRunResult{Info: m.statusInfo}
	default:
		if m.confirm != nil || m.prompt != nil || m.picker != nil || m.output != nil {
			return ShellRunResult{Interactive: true}
		}
		if m.statusErr != "" {
			return ShellRunResult{Err: errors.New(m.statusErr)}
		}
		return ShellRunResult{Info: m.statusInfo}
	}
}
