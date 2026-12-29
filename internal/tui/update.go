package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"

	"github.com/0froq/termcast/internal/ooresolve"
)

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.input.SetWidth(inputTextWidth(m.width))
		if m.actionPanel {
			m.actionInput.SetWidth(maxInt(16, minInt(44, inputTextWidth(m.width)-2)))
		}
		if m.prompt != nil {
			m.prompt.Input.SetWidth(inputTextWidth(m.width))
		}
		if m.picker != nil {
			m.picker.Input.SetWidth(inputTextWidth(m.width))
		}
		if m.output != nil && m.output.Kind == "fullOutput" {
			m.output.Viewport.SetWidth(maxInt(20, m.width-6))
			m.output.Viewport.SetHeight(maxInt(3, m.height-5))
		}
		if m.shellSession != nil {
			m.resizeShellSession()
		}
		return m, nil

	case tea.BackgroundColorMsg:
		if msg.IsDark() != currentDark {
			setDarkBackground(msg.IsDark())
			return m, tea.ClearScreen
		}
		return m, nil

	case uv.DarkColorSchemeEvent:
		if !currentDark {
			setDarkBackground(true)
			return m, tea.ClearScreen
		}
		return m, nil

	case uv.LightColorSchemeEvent:
		if currentDark {
			setDarkBackground(false)
			return m, tea.ClearScreen
		}
		return m, nil

	case tea.FocusMsg:
		m.resetShellWhenIdle()
		m.applyFocusSelection()
		return m, tea.Batch(tea.RequestBackgroundColor, m.reloadAppsCmd(), m.loadRunningAppsCmd())

	case tea.BlurMsg:
		m.resetShellWhenIdle()
		m.rememberInputSelection()
		return m, nil

	case tea.ImageSupportMsg:
		m.setImageCellSize(msg.CellWidth, msg.CellHeight)
		return m, nil

	case appsLoadedMsg:
		if msg.err == nil {
			m.apps = msg.list
			m.needAppScan = false
			m.buildAppCandidates()
			if m.mode == ModeRoot || m.mode == ModePin || m.mode == ModeApps {
				m.refreshResults()
			}
		}
		return m, nil

	case runningAppsMsg:
		if msg.err == nil {
			m.running = msg.list
			m.buildAppCandidates()
			if m.mode == ModeRoot || m.mode == ModePin || m.mode == ModeApps {
				m.refreshResults()
			}
		}
		return m, nil

	case daemonPingMsg:
		m.pingSeq++
		m.daemonRunning = msg.running
		var cmds []tea.Cmd
		if m.mode == ModeClipboard {
			if msg.running {
				m.reloadClipboard()
			}
			m.refreshResults()
			if ogCmd := m.maybeRequestOGPreview(); ogCmd != nil {
				cmds = append(cmds, ogCmd)
			}
		}
		if m.mode == ModeClipboard && !msg.running {
			seq := m.pingSeq
			cmds = append(cmds, tea.Tick(time.Second, func(time.Time) tea.Msg {
				return daemonPingTickMsg{seq: seq}
			}))
		}
		if !msg.running && len(m.rates) == 0 && !m.ratesFetching && !m.ratesTried {
			m.ratesFetching = true
			m.ratesTried = true
			cmds = append(cmds, m.ratesFetchCmd())
		}
		return m, tea.Batch(cmds...)

	case daemonPingTickMsg:
		if msg.seq != m.pingSeq || m.mode != ModeClipboard || m.daemonRunning {
			return m, nil
		}
		return m, m.pingDaemonCmd()

	case actionDoneMsg:
		if msg.err != nil {
			m.setStatusErr(msg.err)
			return m, nil
		}
		if msg.quit {
			return m, tea.Quit
		}
		if msg.reset {
			return m, m.switchMode(ModeRoot, "")
		}
		if msg.info != "" {
			m.setStatusInfo(msg.info)
		}
		var cmds []tea.Cmd
		if msg.refreshLO {
			cmds = append(cmds, m.refreshLOCmd())
		}
		return m, tea.Batch(cmds...)

	case ratesRefreshedMsg:
		m.ratesFetching = false
		if msg.err == nil && len(msg.rates) > 0 {
			m.rates = msg.rates
			m.ratesAt = msg.at
			if m.mode == ModeRoot {
				m.refreshResults()
			}
		}
		return m, nil

	case fileDebounceMsg:
		if msg.seq != m.fileSeq || m.mode != ModeFiles || msg.query != m.query {
			return m, nil
		}
		if m.fileCancel != nil {
			m.fileCancel()
		}
		ctx, cancel := context.WithCancel(context.Background())
		m.fileCancel = cancel
		m.fileSearching = true
		searcher := m.fileSearcher
		seq, q := msg.seq, msg.query
		cmd := func() tea.Msg {
			results, err := searcher.Search(ctx, q)
			return fileResultsMsg{seq: seq, files: results, err: err}
		}
		return m, cmd

	case fileResultsMsg:
		if msg.seq != m.fileSeq {
			return m, nil
		}
		m.fileSearching = false
		if errors.Is(msg.err, context.Canceled) {
			return m, nil
		}
		if msg.err != nil {
			m.fileErr = msg.err
			m.fileResults = nil
		} else {
			m.fileErr = nil
			m.fileResults = msg.files
		}
		m.buildFileCandidates()
		if m.mode == ModeFiles {
			m.refreshResults()
		}
		return m, nil

	case ooDebounceMsg:
		if msg.seq != m.ooSeq || (m.mode != ModeRoot && m.mode != ModePin) || msg.query != m.query || m.ooDisabled || m.ooResolver == nil {
			return m, nil
		}
		resolver := m.ooResolver
		seq, q := msg.seq, msg.query
		cmd := func() tea.Msg {
			plan, ok, err := resolver.Resolve(q)
			return ooResultMsg{seq: seq, query: q, plan: plan, ok: ok, err: err}
		}
		return m, cmd

	case ooResultMsg:
		if msg.seq != m.ooSeq || msg.query != m.query {
			return m, nil
		}
		if msg.err != nil {
			m.ooDisabled = true
			m.ooTarget = ""
			m.ooPlan = ooresolve.Plan{}
			m.ooQuery = ""
		} else if msg.ok {
			m.ooTarget = msg.plan.Display
			m.ooPlan = msg.plan
			m.ooQuery = msg.query
		} else {
			m.ooTarget = ""
			m.ooPlan = ooresolve.Plan{}
			m.ooQuery = ""
		}
		if m.mode == ModeRoot || m.mode == ModePin {
			m.refreshResults()
		}
		return m, nil

	case loLoadedMsg:
		if msg.seq != m.loSeq {
			return m, nil
		}
		m.loLoading = false
		if msg.err != nil {
			m.loErr = msg.err
			m.loServers = nil
		} else {
			m.loErr = nil
			m.loServers = msg.servers
		}
		m.buildLOCandidates()
		if m.mode == ModeLO {
			m.refreshResults()
		}
		return m, nil

	case scriptDoneMsg:
		return m.handleScriptDone(msg)

	case shellOutputMsg:
		return m.handleShellOutput(msg)

	case shellExitMsg:
		return m.handleShellExit(msg)

	case pluginDebounceMsg:
		return m.handlePluginDebounce(msg)

	case pluginQueryMsg:
		return m.handlePluginQuery(msg)

	case pluginPreviewMsg:
		return m.handlePluginPreview(msg)

	case ogPreviewMsg:
		return m.handleOGPreview(msg)

	case pluginInvokeMsg:
		return m.handlePluginInvoke(msg)

	case tea.MouseMsg:
		if m.mode == ModeShell {
			return m.handleShellMouse(msg)
		}
		return m.handleListMouse(msg)

	case tea.KeyPressMsg:
		return m.handleKey(msg)
	case tea.PasteMsg:
		return m.handlePaste(msg)
	}
	return m, nil
}

func (m *Model) handleScriptDone(msg scriptDoneMsg) (tea.Model, tea.Cmd) {
	res := msg.result
	switch msg.script.Mode {
	case "silent":
		if res.Err != nil {
			m.setStatusErr(fmt.Errorf("Script failed: %w", res.Err))
			return m, nil
		}
		if res.ExitCode != 0 {
			m.setStatusErr(fmt.Errorf("Script exited with code %d: %s", res.ExitCode, strings.TrimSpace(firstNonEmpty(res.Stderr, res.Stdout))))
			return m, nil
		}
		m.setStatusInfo(firstNonEmpty(msg.script.Title, "Done"))
		return m, nil

	case "inline":
		text := res.Stdout
		errText := ""
		if res.Err != nil {
			errText = res.Err.Error()
		} else if res.ExitCode != 0 {
			errText = fmt.Sprintf("Exit code %d", res.ExitCode)
		}
		if res.Stderr != "" {
			if errText != "" {
				errText += "\n"
			}
			errText += strings.TrimSpace(res.Stderr)
		}
		if strings.TrimSpace(text) == "" && res.Stderr != "" {
			text = res.Stderr
		}
		m.output = &outputState{
			Kind:  "inline",
			Title: msg.script.Title,
			Text:  text,
			Copy:  strings.TrimRight(res.Stdout, "\n"),
			Error: errText,
		}
		return m, nil

	case "fullOutput":
		content := res.Stdout
		if res.Stderr != "" {
			if content != "" && !strings.HasSuffix(content, "\n") {
				content += "\n"
			}
			content += res.Stderr
		}
		w := m.width
		if w <= 0 {
			w = 80
		}
		h := m.height
		if h <= 0 {
			h = 24
		}
		vp := viewport.New(viewport.WithWidth(maxInt(20, w-6)), viewport.WithHeight(maxInt(3, h-5)))
		vp.SetContent(content)
		errText := ""
		if res.Err != nil {
			errText = res.Err.Error()
		}
		m.output = &outputState{
			Kind:     "fullOutput",
			Title:    msg.script.Title,
			Text:     content,
			Copy:     strings.TrimRight(res.Stdout, "\n"),
			Error:    errText,
			Viewport: vp,
		}
		return m, nil

	default:
		m.setStatusInfo(firstNonEmpty(msg.script.Title, "Done"))
		return m, nil
	}
}

func (m *Model) handlePaste(msg tea.PasteMsg) (tea.Model, tea.Cmd) {
	if m.mode == ModeShell && m.shellSession != nil {
		m.shellSession.emu.Paste(msg.Content)
		return m, nil
	}
	if m.confirm != nil || m.output != nil {
		return m, nil
	}
	if m.actionPanel {
		prev := m.actionInput.Value()
		var cmd tea.Cmd
		m.actionInput, cmd = m.actionInput.Update(msg)
		if m.actionInput.Value() != prev {
			m.actionIndex = 0
		}
		return m, cmd
	}
	if m.prompt != nil {
		var cmd tea.Cmd
		m.prompt.Input, cmd = m.prompt.Input.Update(msg)
		return m, cmd
	}
	if m.picker != nil {
		p := m.picker
		var cmd tea.Cmd
		p.Input, cmd = p.Input.Update(msg)
		m.updatePicker()
		return m, cmd
	}
	prev := m.input.Value()
	if m.inputSelected {
		m.inputSelected = false
		m.input.SetValue("")
		m.input.SetCursor(0)
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	if m.input.Value() != prev {
		qcmd := m.onInputChanged()
		return m, tea.Batch(cmd, qcmd)
	}
	return m, cmd
}

func (m *Model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if m.mode == ModeShell {
		if key == m.quitKey() {
			return m, tea.Quit
		}
		return m.handleShellKey(msg)
	}
	if key == "ctrl+c" || key == m.quitKey() {
		return m, tea.Quit
	}

	if m.confirm != nil {
		switch key {
		case "enter":
			c := m.confirm
			m.confirm = nil
			return m, m.runActionNow(c.CandidateKey, c.Action)
		case "esc":
			m.confirm = nil
			m.setStatusInfo("Cancelled")
		}
		return m, nil
	}

	if m.prompt != nil {
		switch key {
		case "esc":
			m.prompt = nil
			return m, nil
		case "enter":
			p := m.prompt
			p.Values[p.Index] = p.Input.Value()
			p.Index++
			if p.Index >= len(p.Labels) {
				values := append([]string(nil), p.Values...)
				m.prompt = nil
				switch p.Kind {
				case "snippet":
					return m, m.copySnippetWithArgs(p.Snippet, values)
				case "plugin":
					params := make(map[string]string, len(p.PluginParamNames))
					for i, name := range p.PluginParamNames {
						if i < len(values) {
							params[name] = values[i]
						}
					}
					return m, m.invokePluginAction(p.PluginID, p.PluginItemID, p.PluginActionID, p.PluginActionLabel, params)
				default:
					return m, m.executeScript(p.Script, values)
				}
			}
			next := ""
			if p.Index < len(p.Defaults) {
				next = p.Defaults[p.Index]
			}
			p.Input.SetValue(next)
			return m, p.Input.Focus()
		default:
			var cmd tea.Cmd
			m.prompt.Input, cmd = m.prompt.Input.Update(msg)
			return m, cmd
		}
	}

	if m.picker != nil {
		p := m.picker
		switch key {
		case "esc":
			m.picker = nil
			return m, nil
		case "enter":
			if len(p.Apps) == 0 {
				return m, nil
			}
			app, f := p.Apps[p.Selected], p.File
			m.picker = nil
			return m, m.runOpenFileWith(f, app)
		case "up", "ctrl+p":
			if p.Selected > 0 {
				p.Selected--
			}
			return m, nil
		case "down", "ctrl+n", "ctrl+j":
			if p.Selected < len(p.Apps)-1 {
				p.Selected++
			}
			return m, nil
		default:
			var cmd tea.Cmd
			p.Input, cmd = p.Input.Update(msg)
			m.updatePicker()
			return m, cmd
		}
	}

	if m.output != nil {
		switch key {
		case "esc":
			m.output = nil
			return m, m.switchMode(ModeRoot, "")
		case "enter":
			if m.output.Copy != "" {
				return m, m.copyTextCmd(m.output.Copy)
			}
			return m, nil
		}
		if m.output.Kind == "fullOutput" {
			var cmd tea.Cmd
			m.output.Viewport, cmd = m.output.Viewport.Update(msg)
			return m, cmd
		}
		return m, nil
	}

	if m.actionPanel {
		actions := m.filteredActions()
		switch key {
		case "esc":
			if m.actionInput.Value() != "" {
				m.actionInput.SetValue("")
				m.actionIndex = 0
				return m, nil
			}
			m.actionPanel = false
			return m, nil
		case "up", "ctrl+p":
			if m.actionIndex > 0 {
				m.actionIndex--
			}
			return m, nil
		case "down", "ctrl+n", "ctrl+j":
			if m.actionIndex < len(actions)-1 {
				m.actionIndex++
			}
			return m, nil
		case "enter":
			if len(actions) == 0 || m.actionIndex < 0 || m.actionIndex >= len(actions) {
				return m, nil
			}
			a := actions[m.actionIndex]
			m.actionPanel = false
			return m, m.executeAction(m.actionCand.Key, a)
		default:
			prev := m.actionInput.Value()
			var cmd tea.Cmd
			m.actionInput, cmd = m.actionInput.Update(msg)
			if m.actionInput.Value() != prev {
				m.actionIndex = 0
			}
			return m, cmd
		}
	}

	if m.inputSelected {
		if handled, cmd := m.handleSelectedInputKey(msg); handled {
			return m, cmd
		}
	}

	if key == m.cfg.Keys.ActionPanel && !m.actionMode {
		return m, m.openActionPanel()
	}
	switch key {
	case "up", "ctrl+p":
		m.moveSelection(-1)
		return m, tea.Batch(m.maybeRequestPluginPreview(), m.maybeRequestOGPreview())
	case "down", "ctrl+n", "ctrl+j":
		m.moveSelection(1)
		return m, tea.Batch(m.maybeRequestPluginPreview(), m.maybeRequestOGPreview())
	case "enter":
		return m, m.activateSelected()
	case "esc":
		if m.actionMode {
			m.resetActionMode()
			return m, m.switchMode(ModeRoot, "")
		}
		if m.mode != ModeRoot {
			return m, m.switchMode(ModeRoot, "")
		}
		return m, nil
	case "backspace":
		if m.input.Value() == "" && m.actionMode {
			m.leaveActionModeToOwner()
			return m, nil
		}
		if m.input.Value() == "" && m.mode != ModeRoot {
			return m, m.switchMode(ModeRoot, "")
		}
	}

	prev := m.input.Value()
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	if m.input.Value() != prev {
		qcmd := m.onInputChanged()
		return m, tea.Batch(cmd, qcmd)
	}
	return m, cmd
}
