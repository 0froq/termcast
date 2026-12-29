package tui

import (
	"context"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/0froq/termcast/internal/apps"
	"github.com/0froq/termcast/internal/daemon"
	"github.com/0froq/termcast/internal/files"
	"github.com/0froq/termcast/internal/integrations"
	"github.com/0froq/termcast/internal/ooresolve"
	"github.com/0froq/termcast/internal/paths"
	"github.com/0froq/termcast/internal/rates"
	"github.com/0froq/termcast/internal/scripts"
)

type appsLoadedMsg struct {
	list []apps.App
	err  error
}

type runningAppsMsg struct {
	list []apps.RunningApp
	err  error
}

type daemonPingMsg struct{ running bool }

type daemonPingTickMsg struct{ seq int }

type ratesRefreshedMsg struct {
	rates map[string]float64
	at    time.Time
	err   error
}

type fileDebounceMsg struct {
	seq   int
	query string
}

type fileResultsMsg struct {
	seq   int
	files []files.File
	err   error
}

type ooDebounceMsg struct {
	seq   int
	query string
}

type ooResultMsg struct {
	seq   int
	query string
	plan  ooresolve.Plan
	ok    bool
	err   error
}

type loLoadedMsg struct {
	seq     int
	servers []integrations.LoServer
	err     error
}

type scriptDoneMsg struct {
	script scripts.Script
	result scripts.RunResult
}

type actionDoneMsg struct {
	err       error
	info      string
	quit      bool
	refreshLO bool
	reset     bool
}

func (m *Model) scanAppsCmd() tea.Cmd {
	st := m.store
	nowFn := m.nowFn
	scan := m.scanAppsFn
	return func() tea.Msg {
		if scan == nil {
			scan = apps.ScanDefault
		}
		list, err := scan()
		if err == nil && st != nil {
			_ = apps.SyncStore(st, list, nowFn())
		}
		return appsLoadedMsg{list: list, err: err}
	}
}

// reloadAppsCmd refreshes the app index without restarting termcast. It asks
// the daemon to rescan when it is running, and scans directly otherwise.
func (m *Model) reloadAppsCmd() tea.Cmd {
	st := m.store
	nowFn := m.nowFn
	scan := m.scanAppsFn
	return func() tea.Msg {
		if _, err := daemon.SendCommand(paths.SocketPath(), "refresh-apps", 5*time.Second); err == nil && st != nil {
			if cached, ok, err := apps.LoadCached(st); err == nil && ok {
				return appsLoadedMsg{list: cached}
			}
		}
		if scan == nil {
			scan = apps.ScanDefault
		}
		list, err := scan()
		if err != nil {
			return appsLoadedMsg{err: err}
		}
		if st != nil {
			_ = apps.SyncStore(st, list, nowFn())
		}
		return appsLoadedMsg{list: list}
	}
}

func (m *Model) loadRunningAppsCmd() tea.Cmd {
	return func() tea.Msg {
		list, err := apps.Running()
		return runningAppsMsg{list: list, err: err}
	}
}

func (m *Model) pingDaemonCmd() tea.Cmd {
	path := paths.SocketPath()
	return func() tea.Msg {
		resp, err := daemon.SendCommand(path, "ping", 200*time.Millisecond)
		return daemonPingMsg{running: err == nil && strings.TrimSpace(resp) == "pong"}
	}
}

func (m *Model) ratesFetchCmd() tea.Cmd {
	st := m.store
	nowFn := m.nowFn
	fetcher := rates.Fetcher{
		URL:   rates.DefaultURL,
		Fetch: rates.DefaultFetch,
		Now:   nowFn,
		Save: func(r map[string]float64, at time.Time) error {
			if st != nil {
				return st.ReplaceRates(r, at)
			}
			return nil
		},
	}
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		r, at, err := fetcher.Refresh(ctx)
		return ratesRefreshedMsg{rates: r, at: at, err: err}
	}
}

func (m *Model) refreshLOCmd() tea.Cmd {
	m.loSeq++
	seq := m.loSeq
	m.loErr = nil
	if strings.TrimSpace(m.cfg.Integrations.LO) == "" {
		m.loLoading = false
		m.loServers = nil
		m.loCands = nil
		return nil
	}
	m.loLoading = true
	client := m.loClient
	return func() tea.Msg {
		servers, err := client.List(context.Background())
		return loLoadedMsg{seq: seq, servers: servers, err: err}
	}
}

// queryChangedCmds clears stale async results and schedules the debounced oo
// preview and file search for the current mode/query.
func (m *Model) queryChangedCmds() tea.Cmd {
	m.ooSeq++
	m.ooTarget = ""
	m.ooPlan = ooresolve.Plan{}
	m.ooQuery = ""
	var cmds []tea.Cmd
	if (m.mode == ModeRoot || m.mode == ModePin) && m.query != "" && !m.ooDisabled && m.ooResolver != nil {
		seq, q := m.ooSeq, m.query
		cmds = append(cmds, tea.Tick(120*time.Millisecond, func(time.Time) tea.Msg {
			return ooDebounceMsg{seq: seq, query: q}
		}))
	}

	if m.fileCancel != nil {
		m.fileCancel()
		m.fileCancel = nil
	}
	m.fileSeq++
	if m.mode == ModeFiles {
		if len([]rune(m.query)) < 2 {
			m.fileResults = nil
			m.fileErr = nil
			m.fileSearching = false
			m.buildFileCandidates()
		} else {
			seq, q := m.fileSeq, m.query
			cmds = append(cmds, tea.Tick(80*time.Millisecond, func(time.Time) tea.Msg {
				return fileDebounceMsg{seq: seq, query: q}
			}))
		}
	} else {
		m.fileSearching = false
	}
	if pluginCmd := m.pluginQueryChangedCmds(); pluginCmd != nil {
		cmds = append(cmds, pluginCmd)
	}
	return tea.Batch(cmds...)
}

func (m *Model) switchMode(mode Mode, query string) tea.Cmd {
	if mode == ModeShell {
		return m.enterShellMode(query)
	}
	m.pluginViewID = ""
	return m.enterMode(mode, query)
}

func (m *Model) enterMode(mode Mode, query string) tea.Cmd {
	m.resetActionMode()
	m.inputSelected = false
	m.mode = mode
	m.query = strings.TrimSpace(query)
	m.input.SetValue(m.query)
	m.input.Placeholder = m.placeholderFor(mode)
	m.input.SetWidth(inputTextWidth(m.width))
	m.selected = 0
	m.actionPanel = false
	m.actionIndex = 0
	m.statusErr = ""
	m.statusInfo = ""

	var cmds []tea.Cmd
	switch mode {
	case ModeClipboard:
		m.reloadClipboard()
		cmds = append(cmds, m.pingDaemonCmd())
	case ModeEmoji:
		m.ensureEmoji()
	case ModeLO:
		cmds = append(cmds, m.refreshLOCmd())
	}
	cmds = append(cmds, m.queryChangedCmds())
	m.rebuildCandidates()
	m.recomputeRanked()
	if ogCmd := m.maybeRequestOGPreview(); ogCmd != nil {
		cmds = append(cmds, ogCmd)
	}
	return tea.Batch(cmds...)
}

func (m *Model) onInputChanged() tea.Cmd {
	m.inputSelected = false
	value := m.input.Value()
	if m.actionMode {
		m.query = compactActionToken(value)
		m.selected = 0
		m.statusErr = ""
		m.statusInfo = ""
		m.rebuildCandidates()
		m.recomputeRanked()
		return nil
	}
	if owner, dot, ok := m.matchActionQuery(value); ok {
		m.enterActionMode(owner, dot, value)
		return nil
	}
	if m.mode == ModeRoot {
		if mode, rest, ok := m.matchPrefix(value); ok {
			return m.switchMode(mode, rest)
		}
		if id, rest, ok := m.matchPluginPrefix(value); ok {
			return m.switchPluginView(id, rest)
		}
	}
	m.query = strings.TrimSpace(value)
	m.selected = 0
	m.statusErr = ""
	m.statusInfo = ""
	cmd := m.queryChangedCmds()
	m.rebuildCandidates()
	m.recomputeRanked()
	if ogCmd := m.maybeRequestOGPreview(); ogCmd != nil {
		return tea.Batch(cmd, ogCmd)
	}
	return cmd
}

func (m *Model) refreshResults() {
	m.rebuildCandidates()
	m.recomputeRanked()
}
