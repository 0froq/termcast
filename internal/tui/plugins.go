package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"

	"github.com/0froq/termcast/internal/plugins"
)

type pluginDebounceMsg struct {
	seq      int
	query    string
	mode     Mode
	pluginID string
	ids      []string
}

type pluginQueryMsg struct {
	seq      int
	query    string
	mode     Mode
	pluginID string
	results  map[string][]plugins.Item
	errs     map[string]error
}

type pluginPreviewMsg struct {
	seq     int
	key     string
	preview string
	image   string
	err     error
}

type pluginInvokeMsg struct {
	pluginName  string
	actionLabel string
	result      plugins.InvokeResult
	err         error
}

func (m *Model) loadPlugins() {
	m.pluginByID = map[string]plugins.Manifest{}
	m.pluginPrefixes = map[string]string{}
	m.pluginCands = map[string][]Candidate{}
	m.pluginErrByID = map[string]string{}
	m.pluginPreviewDone = map[string]bool{}

	manifests, loadErr := plugins.ScanDirs(m.cfg.Plugins.Dirs)
	if loadErr != nil {
		m.appendStatusErr(loadErr)
	}
	active := plugins.Active(manifests)
	m.pluginManifests = active

	reserved := map[string]string{}
	for name, prefix := range map[string]string{
		"apps": m.cfg.Prefixes.Apps, "clipboard": m.cfg.Prefixes.Clipboard,
		"files": m.cfg.Prefixes.Files, "emoji": m.cfg.Prefixes.Emoji,
		"snippets": m.cfg.Prefixes.Snippets, "scripts": m.cfg.Prefixes.Scripts,
		"system": m.cfg.Prefixes.System, "lo": m.cfg.Prefixes.LO,
	} {
		p := strings.ToLower(strings.TrimSpace(prefix))
		if p != "" {
			reserved[p] = name
		}
	}
	for _, pm := range active {
		if _, dup := m.pluginByID[pm.ID]; dup {
			continue
		}
		m.pluginByID[pm.ID] = pm
		if !pm.SupportsPrefix() {
			continue
		}
		if owner, used := reserved[pm.Prefix]; used {
			m.appendStatusErr(fmt.Errorf("plugin %s: prefix %q conflicts with %s", pm.Name, pm.Prefix, owner))
			continue
		}
		reserved[pm.Prefix] = "plugin " + pm.ID
		m.pluginPrefixes[pm.Prefix] = pm.ID
	}
	if len(active) > 0 {
		m.pluginMgr = plugins.NewManager(active, plugins.Options{Cwd: m.cwd})
	}
}

func (m *Model) appendStatusErr(err error) {
	if err == nil {
		return
	}
	if m.statusErr == "" {
		m.statusErr = err.Error()
		return
	}
	m.statusErr += "; " + err.Error()
}

func (m *Model) Close() {
	m.closeShell()
	if m.pluginMgr != nil {
		m.pluginMgr.Close()
	}
}

func (m *Model) matchPluginPrefix(value string) (string, string, bool) {
	space := strings.IndexByte(value, ' ')
	if space < 0 {
		return "", "", false
	}
	token := strings.ToLower(value[:space])
	id, ok := m.pluginPrefixes[token]
	if !ok {
		return "", "", false
	}
	return id, strings.TrimSpace(value[space+1:]), true
}

func (m *Model) pluginPlaceholder() string {
	pm := m.pluginByID[m.pluginViewID]
	name := firstNonEmpty(pm.Name, m.pluginViewID, "plugin")
	return "Search " + name + "…"
}

func (m *Model) pluginPrefixCandidates() []Candidate {
	out := make([]Candidate, 0, len(m.pluginPrefixes))
	for _, pm := range m.pluginManifests {
		if !pm.SupportsPrefix() || m.pluginPrefixes[pm.Prefix] != pm.ID {
			continue
		}
		pm := pm
		prefix := pm.Prefix
		desc := firstNonEmpty(pm.Description, "Plugin view")
		preview := fmt.Sprintf("Open the %s plugin view.\n\nPrefix: %s (type it followed by a space at the start of the query)", pm.Name, prefix)
		out = append(out, Candidate{
			Key:      "prefix:" + prefix,
			Title:    prefix,
			Subtitle: pm.Name,
			Preview:  preview,
			Texts:    []string{prefix, pm.Name, desc},
			Keywords: []string{"plugin", "插件", pm.Name},
			Weight:   0.9,
			Actions: []Action{{
				Label: "Open View",
				Run:   func(m *Model) tea.Cmd { return m.switchPluginView(pm.ID, "") },
			}},
		})
	}
	return out
}

func (m *Model) pluginRootCandidates() []Candidate {
	var out []Candidate
	for _, pm := range m.pluginManifests {
		if pm.SupportsRoot() {
			out = append(out, m.pluginCands[pm.ID]...)
		}
	}
	return out
}

func (m *Model) switchPluginView(pluginID, query string) tea.Cmd {
	if _, ok := m.pluginByID[pluginID]; !ok {
		return nil
	}
	m.pluginViewID = pluginID
	return m.enterMode(ModePlugin, query)
}

func (m *Model) pluginCandidates(pm plugins.Manifest, items []plugins.Item) []Candidate {
	out := make([]Candidate, 0, len(items))
	for _, item := range items {
		item := item
		key := "plugin:" + pm.ID + ":" + item.ID
		texts := make([]string, 0, 2+len(item.Searchable))
		texts = append(texts, item.Title, item.Subtitle)
		texts = append(texts, item.Searchable...)
		actions := make([]Action, 0, len(item.Actions))
		for _, pa := range item.Actions {
			pa := pa
			label := firstNonEmpty(pa.Label, pa.ID)
			action := Action{Label: label, Confirm: pa.Confirm, Destructive: pa.Destructive}
			if len(pa.Params) == 0 {
				action.Run = func(m *Model) tea.Cmd {
					return m.invokePluginAction(pm.ID, item.ID, pa.ID, label, nil)
				}
			} else {
				action.Run = func(m *Model) tea.Cmd {
					return m.startPluginActionPrompt(pm, item, pa)
				}
			}
			actions = append(actions, action)
		}
		out = append(out, Candidate{
			Key:          key,
			Title:        item.Title,
			Subtitle:     item.Subtitle,
			Preview:      item.Preview,
			ImagePath:    plugins.NormalizeImagePath(item.Image),
			Texts:        texts,
			Keywords:     []string{"plugin", "插件", pm.Name},
			Weight:       1.0,
			Actions:      actions,
			PluginID:     pm.ID,
			PluginItemID: item.ID,
		})
	}
	return out
}

func (m *Model) startPluginActionPrompt(pm plugins.Manifest, item plugins.Item, action plugins.Action) tea.Cmd {
	labels := make([]string, len(action.Params))
	names := make([]string, len(action.Params))
	defaults := make([]string, len(action.Params))
	for i, param := range action.Params {
		names[i] = param.Name
		labels[i] = firstNonEmpty(param.Label, param.Placeholder, param.Name)
		defaults[i] = param.Default
	}
	p := &promptState{
		Kind:              "plugin",
		Labels:            labels,
		Defaults:          defaults,
		Values:            make([]string, len(labels)),
		PluginID:          pm.ID,
		PluginItemID:      item.ID,
		PluginActionID:    action.ID,
		PluginActionLabel: firstNonEmpty(action.Label, action.ID),
		PluginItemTitle:   item.Title,
		PluginParamNames:  names,
	}
	p.Input = newInput("Enter argument value…")
	p.Input.SetWidth(inputTextWidth(m.width))
	if len(defaults) > 0 && defaults[0] != "" {
		p.Input.SetValue(defaults[0])
	}
	m.prompt = p
	return p.Input.Focus()
}

func (m *Model) invokePluginAction(pluginID, itemID, actionID, actionLabel string, params map[string]string) tea.Cmd {
	if m.pluginMgr == nil {
		m.setStatusErr(errors.New("Plugin manager is unavailable"))
		return nil
	}
	mgr := m.pluginMgr
	name := firstNonEmpty(m.pluginByID[pluginID].Name, pluginID, "Plugin")
	label := firstNonEmpty(actionLabel, actionID)
	return func() tea.Msg {
		res, err := mgr.Invoke(context.Background(), pluginID, itemID, actionID, params)
		return pluginInvokeMsg{pluginName: name, actionLabel: label, result: res, err: err}
	}
}

func (m *Model) pluginQueryChangedCmds() tea.Cmd {
	if m.pluginQueryCancel != nil {
		m.pluginQueryCancel()
		m.pluginQueryCancel = nil
	}
	if m.pluginPreviewCancel != nil {
		m.pluginPreviewCancel()
		m.pluginPreviewCancel = nil
	}
	m.pluginSeq++
	m.pluginPreviewSeq++
	if m.pluginMgr == nil {
		m.pluginLoading = false
		return nil
	}
	if m.pluginCands == nil {
		m.pluginCands = map[string][]Candidate{}
	}
	if m.pluginErrByID == nil {
		m.pluginErrByID = map[string]string{}
	}
	m.pluginPreviewDone = map[string]bool{}

	var ids []string
	switch m.mode {
	case ModeRoot, ModePin:
		for _, pm := range m.pluginManifests {
			if !pm.SupportsRoot() {
				continue
			}
			m.pluginCands[pm.ID] = nil
			delete(m.pluginErrByID, pm.ID)
			if strings.TrimSpace(m.query) != "" {
				ids = append(ids, pm.ID)
			}
		}
	case ModePlugin:
		if _, ok := m.pluginByID[m.pluginViewID]; ok {
			m.pluginCands[m.pluginViewID] = nil
			delete(m.pluginErrByID, m.pluginViewID)
			ids = append(ids, m.pluginViewID)
		}
	}
	if len(ids) == 0 {
		m.pluginLoading = false
		return nil
	}
	m.pluginLoading = true
	seq, query, mode, viewID := m.pluginSeq, m.query, m.mode, m.pluginViewID
	idsCopy := append([]string(nil), ids...)
	return tea.Tick(80*time.Millisecond, func(time.Time) tea.Msg {
		return pluginDebounceMsg{seq: seq, query: query, mode: mode, pluginID: viewID, ids: idsCopy}
	})
}

func (m *Model) handlePluginDebounce(msg pluginDebounceMsg) (tea.Model, tea.Cmd) {
	if m.pluginMgr == nil || len(msg.ids) == 0 {
		return m, nil
	}
	if msg.seq != m.pluginSeq || msg.query != m.query || msg.mode != m.mode {
		return m, nil
	}
	if msg.mode == ModePlugin && msg.pluginID != m.pluginViewID {
		return m, nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.pluginQueryCancel = cancel
	mgr, seq, query, mode, viewID := m.pluginMgr, msg.seq, msg.query, msg.mode, msg.pluginID
	ids := append([]string(nil), msg.ids...)
	return m, func() tea.Msg {
		results := make(map[string][]plugins.Item, len(ids))
		errs := make(map[string]error)
		var mu sync.Mutex
		var wg sync.WaitGroup
		for _, id := range ids {
			id := id
			wg.Add(1)
			go func() {
				defer wg.Done()
				items, err := mgr.Query(ctx, id, query)
				mu.Lock()
				if err != nil {
					errs[id] = err
				} else {
					results[id] = items
				}
				mu.Unlock()
			}()
		}
		wg.Wait()
		return pluginQueryMsg{seq: seq, query: query, mode: mode, pluginID: viewID, results: results, errs: errs}
	}
}

func (m *Model) handlePluginQuery(msg pluginQueryMsg) (tea.Model, tea.Cmd) {
	if msg.seq != m.pluginSeq || msg.query != m.query || msg.mode != m.mode {
		return m, nil
	}
	if msg.mode == ModePlugin && msg.pluginID != m.pluginViewID {
		return m, nil
	}
	m.pluginLoading = false
	if m.pluginCands == nil {
		m.pluginCands = map[string][]Candidate{}
	}
	if m.pluginErrByID == nil {
		m.pluginErrByID = map[string]string{}
	}
	var errMsgs []string
	for _, pm := range m.pluginManifests {
		if err, failed := msg.errs[pm.ID]; failed {
			if errors.Is(err, context.Canceled) {
				continue
			}
			m.pluginErrByID[pm.ID] = err.Error()
			m.pluginCands[pm.ID] = nil
			errMsgs = append(errMsgs, fmt.Sprintf("Plugin %s: %v", pm.Name, err))
			continue
		}
		if items, ok := msg.results[pm.ID]; ok {
			delete(m.pluginErrByID, pm.ID)
			m.pluginCands[pm.ID] = m.pluginCandidates(pm, items)
		}
	}
	if len(errMsgs) > 0 {
		m.setStatusErr(errors.New(strings.Join(errMsgs, "; ")))
	}
	if m.mode == ModeRoot || m.mode == ModePin || m.mode == ModePlugin {
		m.refreshResults()
	}
	return m, m.maybeRequestPluginPreview()
}

func (m *Model) maybeRequestPluginPreview() tea.Cmd {
	if m.pluginPreviewCancel != nil {
		m.pluginPreviewCancel()
		m.pluginPreviewCancel = nil
	}
	m.pluginPreviewSeq++
	seq := m.pluginPreviewSeq
	if m.pluginMgr == nil {
		return nil
	}
	cand, ok := m.selectedCandidate()
	if !ok || cand.PluginID == "" {
		return nil
	}
	if m.pluginPreviewDone == nil {
		m.pluginPreviewDone = map[string]bool{}
	}
	if m.pluginPreviewDone[cand.Key] {
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.pluginPreviewCancel = cancel
	mgr, pluginID, itemID, key := m.pluginMgr, cand.PluginID, cand.PluginItemID, cand.Key
	return func() tea.Msg {
		res, err := mgr.Preview(ctx, pluginID, itemID)
		return pluginPreviewMsg{seq: seq, key: key, preview: res.Preview, image: res.Image, err: err}
	}
}

func (m *Model) handlePluginPreview(msg pluginPreviewMsg) (tea.Model, tea.Cmd) {
	if msg.seq != m.pluginPreviewSeq {
		return m, nil
	}
	if m.pluginPreviewDone == nil {
		m.pluginPreviewDone = map[string]bool{}
	}
	m.pluginPreviewDone[msg.key] = true
	if msg.err != nil {
		if !errors.Is(msg.err, context.Canceled) {
			m.setStatusErr(fmt.Errorf("Plugin preview failed: %w", msg.err))
		}
		return m, nil
	}
	image := plugins.NormalizeImagePath(msg.image)
	changed := false
	for _, list := range m.pluginCands {
		for i := range list {
			if list[i].Key != msg.key {
				continue
			}
			if msg.preview != "" {
				list[i].Preview = msg.preview
				changed = true
			}
			if image != "" {
				list[i].ImagePath = image
				changed = true
			}
		}
	}
	if changed && (m.mode == ModeRoot || m.mode == ModePin || m.mode == ModePlugin) {
		m.refreshResults()
	}
	return m, nil
}

func (m *Model) handlePluginInvoke(msg pluginInvokeMsg) (tea.Model, tea.Cmd) {
	name := firstNonEmpty(msg.pluginName, "Plugin")
	if msg.err != nil {
		m.setStatusErr(fmt.Errorf("%s: %w", name, msg.err))
		return m, nil
	}
	res := msg.result
	if !res.OK {
		m.setStatusErr(fmt.Errorf("%s: %s", name, firstNonEmpty(res.Error, "action failed")))
		return m, nil
	}
	title := firstNonEmpty(msg.actionLabel, msg.pluginName)
	switch res.Display {
	case "status":
		m.setStatusInfo(firstNonEmpty(res.Message, res.Output, "Done"))
		return m, nil
	case "inline":
		text := res.Output
		if text == "" {
			text = res.Message
		}
		m.output = &outputState{
			Kind:  "inline",
			Title: title,
			Text:  text,
			Copy:  strings.TrimRight(text, "\n"),
			Error: res.Error,
		}
		return m, nil
	case "fullOutput":
		text := res.Output
		if text == "" {
			text = res.Message
		}
		w, h := m.width, m.height
		if w <= 0 {
			w = 80
		}
		if h <= 0 {
			h = 24
		}
		vp := viewport.New(viewport.WithWidth(maxInt(20, w-6)), viewport.WithHeight(maxInt(3, h-5)))
		vp.SetContent(text)
		m.output = &outputState{
			Kind:     "fullOutput",
			Title:    title,
			Text:     text,
			Copy:     strings.TrimRight(res.Output, "\n"),
			Error:    res.Error,
			Viewport: vp,
		}
		return m, nil
	default:
		m.setStatusInfo(firstNonEmpty(res.Message, res.Output, "Done"))
		return m, nil
	}
}
