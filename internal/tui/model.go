package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/0froq/termcast/internal/apps"
	"github.com/0froq/termcast/internal/calc"
	"github.com/0froq/termcast/internal/clipboard"
	"github.com/0froq/termcast/internal/config"
	"github.com/0froq/termcast/internal/convert"
	"github.com/0froq/termcast/internal/emoji"
	"github.com/0froq/termcast/internal/executil"
	"github.com/0froq/termcast/internal/files"
	"github.com/0froq/termcast/internal/fuzzy"
	"github.com/0froq/termcast/internal/integrations"
	"github.com/0froq/termcast/internal/paths"
	"github.com/0froq/termcast/internal/scripts"
	"github.com/0froq/termcast/internal/snippets"
	"github.com/0froq/termcast/internal/store"
	"github.com/0froq/termcast/internal/syscmd"
)

type Mode int

const (
	ModeRoot Mode = iota
	ModeApps
	ModeSystem
	ModeSnippets
	ModeScripts
	ModeClipboard
	ModeFiles
	ModeEmoji
	ModeLO
)

// Candidate is one row in the TUI list.
type Candidate struct {
	Key       string
	Title     string
	Subtitle  string
	Preview   string
	ImagePath string
	Texts     []string
	Weight    float64
	Order     int
	Actions   []Action
}

// Action is one entry in the Action Panel. Run receives the live model copy so
// it can set status messages and return the next command.
type Action struct {
	Label       string
	Destructive bool
	Track       bool
	Run         func(m *Model) tea.Cmd
}

type outputState struct {
	Kind     string // inline | fullOutput
	Title    string
	Text     string
	Copy     string
	Error    string
	Viewport viewport.Model
}

type promptState struct {
	Kind    string // snippet | script
	Snippet snippets.Snippet
	Script  scripts.Script
	Labels  []string
	Values  []string
	Index   int
	Input   textinput.Model
}

type confirmState struct {
	CandidateKey string
	Action       Action
}

type pickerState struct {
	File     files.File
	Input    textinput.Model
	Apps     []apps.App
	Selected int
}

// Options configure the TUI model.
type Options struct {
	Config     config.Config
	Store      *store.Store
	Cwd        string
	Pasteboard clipboard.Pasteboard
	Runner     executil.Runner
	Now        func() time.Time
}

type Model struct {
	cfg    config.Config
	store  *store.Store
	cwd    string
	pb     clipboard.Pasteboard
	runner executil.Runner
	nowFn  func() time.Time

	width, height int
	input         textinput.Model
	mode          Mode
	query         string
	selected      int

	candidates []Candidate
	results    []Candidate

	apps          []apps.App
	running       []apps.RunningApp
	appCandidates []Candidate
	needAppScan   bool
	sysCandidates []Candidate
	snippets      []snippets.Snippet
	snippetCands  []Candidate
	scripts       []scripts.Script
	scriptCands   []Candidate
	emojiLib      *emoji.Library
	emojiCands    []Candidate
	emojiByKey    map[string]Candidate
	clipItems     []store.ClipboardItem
	clipCands     []Candidate
	clipboardKind string // "", "text", "image"
	daemonRunning bool
	fileSearcher  *files.Searcher
	fileResults   []files.File
	fileCands     []Candidate
	fileErr       error
	fileSearching bool
	fileSeq       int
	fileCancel    func()
	ooTarget      string
	ooQuery       string
	ooSeq         int
	ooCancel      func()
	ooDisabled    bool
	pingSeq       int
	ooClient      *integrations.OO
	loClient      *integrations.LO
	loServers     []integrations.LoServer
	loCands       []Candidate
	loErr         error
	loLoading     bool
	loSeq         int
	rates         map[string]float64
	ratesAt       time.Time
	ratesFetching bool
	ratesTried    bool
	usage         map[string]store.Usage
	statusErr     string
	statusInfo    string
	actionPanel   bool
	actionIndex   int
	actionCand    Candidate
	confirm       *confirmState
	prompt        *promptState
	output        *outputState
	picker        *pickerState
}

func New(opts Options) *Model {
	cfg := opts.Config
	if cfg.Keys.ActionPanel == "" {
		def := config.Default()
		if cfg.Prefixes == (config.PrefixesConfig{}) {
			cfg.Prefixes = def.Prefixes
		}
		cfg.Keys.ActionPanel = def.Keys.ActionPanel
	}
	if cfg.Currency.Primary == "" {
		def := config.Default()
		cfg.Currency.Primary = def.Currency.Primary
		cfg.Currency.Secondary = def.Currency.Secondary
	}
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	pb := opts.Pasteboard
	if pb == nil {
		pb = clipboard.Default()
	}
	runner := opts.Runner
	if runner == nil {
		runner = executil.OS()
	}
	cwd := opts.Cwd
	if !cfg.General.CwdFromTerminal || cwd == "" {
		if wd, err := os.Getwd(); err == nil {
			cwd = wd
		}
	}
	if cwd == "" {
		cwd = "."
	}

	m := &Model{
		cfg:    cfg,
		store:  opts.Store,
		cwd:    cwd,
		pb:     pb,
		runner: runner,
		nowFn:  nowFn,
		mode:   ModeRoot,
		usage:  map[string]store.Usage{},
		rates:  map[string]float64{},
		fileSearcher: files.New(files.Options{
			Sources:  cfg.Files.Sources,
			ScanDirs: cfg.Files.ScanDirs,
			Limit:    80,
		}),
	}
	m.input = newInput(m.placeholderFor(ModeRoot))
	m.ooClient = integrations.NewOO(cfg.Integrations.OO, cwd, integrations.OSRun)
	m.loClient = integrations.NewLO(cfg.Integrations.LO, cwd, integrations.OSRun)

	if opts.Store != nil {
		if u, err := m.store.GetUsage(); err == nil && u != nil {
			m.usage = u
		}
		if rs, err := m.store.ListRates(); err == nil {
			for _, r := range rs {
				m.rates[r.Code] = r.Rate
				m.ratesAt = r.FetchedAt
			}
		}
		if cached, ok, err := apps.LoadCached(m.store); err == nil && ok {
			m.apps = cached
		} else {
			m.needAppScan = true
		}
		if items, err := m.store.ListClipboard("", 0); err == nil {
			m.clipItems = items
		}
	} else {
		m.needAppScan = true
	}
	if dir, err := paths.SnippetsDir(); err == nil {
		list, loadErr := snippets.LoadDir(dir)
		m.snippets = list
		if loadErr != nil {
			m.statusErr = loadErr.Error()
		}
	}
	list, loadErr := scripts.ScanDirs(cfg.Scripts.Dirs)
	m.scripts = list
	if loadErr != nil {
		if m.statusErr != "" {
			m.statusErr += "; " + loadErr.Error()
		} else {
			m.statusErr = loadErr.Error()
		}
	}
	m.buildAppCandidates()
	m.sysCandidates = buildSysCandidates()
	m.buildSnippetCandidates()
	m.buildScriptCandidates()
	m.buildClipboardCandidates()
	return m
}

func newInput(placeholder string) textinput.Model {
	ti := textinput.New()
	ti.Prompt = "› "
	ti.Placeholder = placeholder
	ti.CharLimit = 512
	ti.Width = 60
	return ti
}

func (m *Model) Init() tea.Cmd {
	focus := m.input.Focus()
	cmds := []tea.Cmd{focus, m.pingDaemonCmd(), m.loadRunningAppsCmd()}
	if m.needAppScan {
		cmds = append(cmds, m.scanAppsCmd())
	}
	return tea.Batch(cmds...)
}

func (m *Model) now() time.Time { return m.nowFn() }

func (m *Model) placeholderFor(mode Mode) string {
	switch mode {
	case ModeApps:
		return "搜索应用…"
	case ModeSystem:
		return "搜索系统命令…"
	case ModeSnippets:
		return "搜索 Snippet…"
	case ModeScripts:
		return "搜索脚本命令…"
	case ModeClipboard:
		return "搜索剪贴板历史…"
	case ModeFiles:
		return "搜索文件（至少 2 个字符）…"
	case ModeEmoji:
		return "搜索 emoji（中英文关键词）…"
	case ModeLO:
		return "过滤端口、框架或仓库…"
	default:
		return "搜索应用、命令、片段、计算，或输入 clip / file / emoji / lo"
	}
}

func (m *Model) modeLabel() string {
	switch m.mode {
	case ModeApps:
		return "apps"
	case ModeSystem:
		return "system"
	case ModeSnippets:
		return "snippets"
	case ModeScripts:
		return "scripts"
	case ModeClipboard:
		if m.clipboardKind != "" {
			return "clipboard:" + m.clipboardKind
		}
		return "clipboard"
	case ModeFiles:
		return "files"
	case ModeEmoji:
		return "emoji"
	case ModeLO:
		return "lo"
	default:
		return "root"
	}
}

func (m *Model) prefixEntries() []struct {
	prefix string
	mode   Mode
} {
	return []struct {
		prefix string
		mode   Mode
	}{
		{m.cfg.Prefixes.Apps, ModeApps},
		{m.cfg.Prefixes.System, ModeSystem},
		{m.cfg.Prefixes.Snippets, ModeSnippets},
		{m.cfg.Prefixes.Scripts, ModeScripts},
		{m.cfg.Prefixes.Clipboard, ModeClipboard},
		{m.cfg.Prefixes.Files, ModeFiles},
		{m.cfg.Prefixes.Emoji, ModeEmoji},
		{m.cfg.Prefixes.LO, ModeLO},
	}
}

func (m *Model) matchPrefix(value string) (Mode, string, bool) {
	for _, entry := range m.prefixEntries() {
		p := strings.ToLower(strings.TrimSpace(entry.prefix))
		if p == "" {
			continue
		}
		if strings.HasPrefix(value, p+" ") {
			return entry.mode, strings.TrimSpace(value[len(p):]), true
		}
	}
	return ModeRoot, "", false
}

func (m *Model) selectedCandidate() (Candidate, bool) {
	if m.selected < 0 || m.selected >= len(m.results) {
		return Candidate{}, false
	}
	return m.results[m.selected], true
}

func (m *Model) moveSelection(delta int) {
	if len(m.results) == 0 {
		return
	}
	next := m.selected + delta
	if next < 0 {
		next = 0
	}
	if next >= len(m.results) {
		next = len(m.results) - 1
	}
	m.selected = next
}

func (m *Model) recomputeRanked() {
	if m.mode == ModeEmoji && m.emojiLib != nil {
		entries := m.emojiLib.Search(m.query)
		out := make([]Candidate, 0, len(entries))
		for _, e := range entries {
			if c, ok := m.emojiByKey[emojiCandidateKey(e)]; ok {
				out = append(out, c)
			}
		}
		m.results = out
		if m.selected >= len(m.results) {
			m.selected = len(m.results) - 1
		}
		if m.selected < 0 {
			m.selected = 0
		}
		return
	}
	if len(m.candidates) == 0 {
		m.results = nil
		m.selected = 0
		return
	}
	fc := make([]fuzzy.Candidate, len(m.candidates))
	now := m.now()
	for i, c := range m.candidates {
		u := m.usage[c.Key]
		fc[i] = fuzzy.Candidate{
			Key:      c.Key,
			Texts:    c.Texts,
			Weight:   c.Weight,
			Usage:    u.Count,
			LastUsed: u.LastUsedAt,
			Order:    i,
			Target:   i,
		}
	}
	ranked := fuzzy.Rank(m.query, fc, now)
	out := make([]Candidate, 0, len(ranked))
	for _, r := range ranked {
		if idx, ok := r.Candidate.Target.(int); ok && idx >= 0 && idx < len(m.candidates) {
			out = append(out, m.candidates[idx])
		}
	}
	m.results = out
	if m.selected >= len(m.results) {
		m.selected = len(m.results) - 1
	}
	if m.selected < 0 {
		m.selected = 0
	}
}

func (m *Model) appendCandidates(dst []Candidate, list []Candidate) []Candidate {
	for _, c := range list {
		c.Order = len(dst)
		dst = append(dst, c)
	}
	return dst
}

func (m *Model) rebuildCandidates() {
	var out []Candidate
	switch m.mode {
	case ModeRoot:
		out = m.appendCandidates(out, m.appCandidates)
		out = m.appendCandidates(out, m.sysCandidates)
		out = m.appendCandidates(out, m.snippetCands)
		out = m.appendCandidates(out, m.scriptCands)
		out = m.appendCandidates(out, m.dynamicCandidates())
	case ModeApps:
		out = m.appendCandidates(out, m.appCandidates)
	case ModeSystem:
		out = m.appendCandidates(out, m.sysCandidates)
	case ModeSnippets:
		out = m.appendCandidates(out, m.snippetCands)
	case ModeScripts:
		out = m.appendCandidates(out, m.scriptCands)
	case ModeClipboard:
		if m.daemonRunning {
			out = m.appendCandidates(out, m.clipCands)
		}
	case ModeFiles:
		out = m.appendCandidates(out, m.fileCands)
	case ModeEmoji:
		out = m.appendCandidates(out, m.emojiCands)
	case ModeLO:
		out = m.appendCandidates(out, m.loCands)
	}
	m.candidates = out
}

func (m *Model) dynamicCandidates() []Candidate {
	q := m.query
	if q == "" {
		return nil
	}
	var out []Candidate
	if res, ok := calc.Try(q); ok {
		out = append(out, Candidate{
			Key:      "calc:" + q,
			Title:    res,
			Subtitle: "计算器 · 回车复制",
			Preview:  q + " = " + res,
			Texts:    []string{q, res, "calc", "计算器"},
			Weight:   1.25,
			Actions: []Action{{
				Label: "复制结果", Track: true,
				Run: func(m *Model) tea.Cmd { return m.copyTextCmd(res) },
			}},
		})
	}
	if r, ok := convert.Currency(q, m.cfg.Currency.Primary, m.cfg.Currency.Secondary, m.rates, m.ratesAt); ok {
		title, preview, copyText := r.Title, r.Preview, r.CopyText
		out = append(out, Candidate{
			Key:      "currency:" + q,
			Title:    title,
			Subtitle: "汇率换算 · 回车复制",
			Preview:  preview,
			Texts:    []string{q, title, "currency", "汇率"},
			Weight:   1.2,
			Actions: []Action{{
				Label: "复制结果", Track: true,
				Run: func(m *Model) tea.Cmd { return m.copyTextCmd(copyText) },
			}},
		})
	}
	for i, r := range convert.Units(q) {
		title, preview, copyText := r.Title, r.Preview, r.CopyText
		out = append(out, Candidate{
			Key:      fmt.Sprintf("unit:%s:%d", q, i),
			Title:    title,
			Subtitle: "单位换算 · 回车复制",
			Preview:  preview,
			Texts:    []string{q, title, "unit", "单位"},
			Weight:   1.2,
			Actions: []Action{{
				Label: "复制结果", Track: true,
				Run: func(m *Model) tea.Cmd { return m.copyTextCmd(copyText) },
			}},
		})
	}
	if r, ok := convert.TimeDate(q, m.now(), time.Local); ok {
		title, preview, copyText := r.Title, r.Preview, r.CopyText
		out = append(out, Candidate{
			Key:      "time:" + q,
			Title:    title,
			Subtitle: "时间与日期 · 回车复制",
			Preview:  preview,
			Texts:    []string{q, title, "time", "date", "时间", "日期"},
			Weight:   1.15,
			Actions: []Action{{
				Label: "复制结果", Track: true,
				Run: func(m *Model) tea.Cmd { return m.copyTextCmd(copyText) },
			}},
		})
	}
	if m.ooTarget != "" && m.ooQuery == q {
		target, input := m.ooTarget, q
		out = append(out, Candidate{
			Key:      "oo",
			Title:    target,
			Subtitle: "oo · 回车打开",
			Preview:  "oo 解析结果: " + target + "\n\n回车交给 oo 打开",
			Texts:    []string{input, target, "oo"},
			Weight:   0.9,
			Actions: []Action{{
				Label: "打开", Track: true,
				Run: func(m *Model) tea.Cmd { return m.runOOOpen(input) },
			}},
		})
	}
	return out
}

func (m *Model) buildAppCandidates() {
	out := make([]Candidate, 0, len(m.apps))
	for _, app := range m.apps {
		app := app
		running, isRunning := findRunning(app, m.running)
		title := app.DisplayName
		if title == "" {
			title = app.Name
		}
		subtitle := "应用"
		preview := fmt.Sprintf("名称: %s\n文件名: %s\nBundle ID: %s\n路径: %s", title, app.Name, app.BundleID, app.Path)
		if isRunning {
			subtitle = fmt.Sprintf("应用 · 运行中 (PID %d)", running.PID)
			preview += fmt.Sprintf("\n状态: 运行中 (PID %d)", running.PID)
		}
		texts := append([]string{}, app.Names...)
		texts = append(texts, title, "app", "应用")
		actions := []Action{{
			Label: "打开", Track: true,
			Run: func(m *Model) tea.Cmd { return m.runAppOpen(app) },
		}}
		if isRunning {
			pid := running.PID
			actions = append(actions,
				Action{Label: "退出", Track: true, Run: func(m *Model) tea.Cmd { return m.runAppQuit(pid, false) }},
				Action{Label: "强制退出", Track: true, Run: func(m *Model) tea.Cmd { return m.runAppQuit(pid, true) }},
			)
		}
		actions = append(actions, Action{Label: "在 Finder 中显示", Run: func(m *Model) tea.Cmd { return m.runAppReveal(app) }})
		out = append(out, Candidate{
			Key:      "app:" + app.Path,
			Title:    title,
			Subtitle: subtitle,
			Preview:  preview,
			Texts:    texts,
			Weight:   1.0,
			Actions:  actions,
		})
	}
	m.appCandidates = out
}

func buildSysCandidates() []Candidate {
	cmds := syscmd.All()
	out := make([]Candidate, 0, len(cmds))
	for _, cmd := range cmds {
		cmd := cmd
		preview := cmd.Description
		if cmd.Destructive {
			preview += "\n\n⚠ 此操作需要二次确认"
		}
		if cmd.Hint != "" {
			preview += "\n\n提示: " + cmd.Hint
		}
		texts := append([]string{cmd.Title, cmd.Description, cmd.ID, "system", "系统命令"}, cmd.Keywords...)
		out = append(out, Candidate{
			Key:      "sys:" + cmd.ID,
			Title:    cmd.Title,
			Subtitle: cmd.Description,
			Preview:  preview,
			Texts:    texts,
			Weight:   0.8,
			Actions: []Action{{
				Label: "运行", Track: true, Destructive: cmd.Destructive,
				Run: func(m *Model) tea.Cmd { return m.runSysCommand(cmd) },
			}},
		})
	}
	return out
}

func (m *Model) buildSnippetCandidates() {
	out := make([]Candidate, 0, len(m.snippets))
	for _, s := range m.snippets {
		s := s
		texts := append([]string{s.Title, s.Description, "snippet", "片段"}, s.Keywords...)
		preview := s.Content
		if s.Description != "" {
			preview = s.Description + "\n\n" + s.Content
		}
		out = append(out, Candidate{
			Key:      "snippet:" + s.Path,
			Title:    s.Title,
			Subtitle: firstNonEmpty(s.Description, "Snippet"),
			Preview:  preview,
			Texts:    texts,
			Weight:   0.9,
			Actions: []Action{{
				Label: "复制展开结果", Track: true,
				Run: func(m *Model) tea.Cmd { return m.startSnippet(s) },
			}},
		})
	}
	m.snippetCands = out
}

func (m *Model) buildScriptCandidates() {
	out := make([]Candidate, 0, len(m.scripts))
	for _, s := range m.scripts {
		s := s
		title := s.Title
		if s.Icon != "" {
			title = s.Icon + " " + title
		}
		subtitle := s.Description
		if subtitle == "" {
			subtitle = "脚本 · " + s.Mode
		}
		var p strings.Builder
		if s.Description != "" {
			p.WriteString(s.Description + "\n\n")
		}
		fmt.Fprintf(&p, "模式: %s\n路径: %s", s.Mode, s.Path)
		if len(s.Arguments) > 0 {
			p.WriteString("\n参数:")
			for i, a := range s.Arguments {
				fmt.Fprintf(&p, "\n  %d. %s", i+1, firstNonEmpty(a.Placeholder, fmt.Sprintf("参数 %d", i+1)))
			}
		}
		texts := []string{s.Title, s.Description, s.Path, "script", "脚本"}
		for _, a := range s.Arguments {
			texts = append(texts, a.Placeholder)
		}
		out = append(out, Candidate{
			Key:      "script:" + s.Path,
			Title:    title,
			Subtitle: subtitle,
			Preview:  p.String(),
			Texts:    texts,
			Weight:   0.9,
			Actions: []Action{{
				Label: "运行", Track: true,
				Run: func(m *Model) tea.Cmd { return m.startScript(s) },
			}},
		})
	}
	m.scriptCands = out
}

func (m *Model) buildClipboardCandidates() {
	out := make([]Candidate, 0, len(m.clipItems))
	for _, item := range m.clipItems {
		item := item
		if m.clipboardKind != "" && item.Kind != m.clipboardKind {
			continue
		}
		source := firstNonEmpty(item.SourceApp, "未知来源")
		when := item.LastCopiedAt.Local().Format("01-02 15:04")
		var title, subtitle, preview string
		imagePath := ""
		var texts []string
		if item.Kind == "image" {
			imagePath = item.ImagePath
			title = fmt.Sprintf("图片 %d×%d · %s · %s", item.Width, item.Height, strings.ToUpper(firstNonEmpty(item.ImageFormat, "PNG")), files.FormatSize(item.ByteSize))
			preview = fmt.Sprintf("%s\n来源: %s\n时间: %s\n路径: %s", title, source, item.LastCopiedAt.Local().Format("2006-01-02 15:04"), item.ImagePath)
			texts = []string{title, strings.ToLower(item.ImageFormat), source, "image", "图片"}
		} else {
			title = clipTextPreview(item.Text)
			preview = item.Text
			texts = []string{item.Text, source, "clipboard", "文本"}
		}
		pin := ""
		if item.Pinned {
			pin = "置顶 · "
		}
		subtitle = fmt.Sprintf("%s%s · %s · %s", pin, kindLabel(item.Kind), source, when)
		texts = append(texts, subtitle)

		copyAction := func(m *Model) tea.Cmd {
			if m.store != nil {
				_ = m.store.TouchClipboard(item.ID, m.now())
			}
			if item.Kind == "image" {
				return m.copyImageToClipboard(item.ImagePath, false)
			}
			return m.copyTextCmd(item.Text)
		}
		pasteAction := func(m *Model) tea.Cmd {
			if item.Kind == "image" {
				return m.copyImageToClipboard(item.ImagePath, true)
			}
			return m.copyToClipboard(item.Text, true)
		}
		pinLabel := "置顶"
		if item.Pinned {
			pinLabel = "取消置顶"
		}
		actions := []Action{
			{Label: "复制", Track: true, Run: copyAction},
			{Label: "粘贴", Track: true, Run: pasteAction},
			{Label: pinLabel, Run: func(m *Model) tea.Cmd {
				if m.store == nil {
					return nil
				}
				if err := m.store.SetClipboardPinned(item.ID, !item.Pinned); err != nil {
					m.setStatusErr(err)
					return nil
				}
				m.refreshClipboardView()
				return nil
			}},
			{Label: "删除", Run: func(m *Model) tea.Cmd {
				if m.store == nil {
					return nil
				}
				path, err := m.store.DeleteClipboard(item.ID)
				if err != nil {
					m.setStatusErr(err)
					return nil
				}
				if path != "" {
					_ = os.Remove(path)
				}
				m.refreshClipboardView()
				return nil
			}},
		}
		if item.Kind == "image" {
			actions = append(actions, Action{Label: "Quick Look", Run: func(m *Model) tea.Cmd { return quickLookCmd(item.ImagePath) }})
		}
		actions = append(actions,
			Action{Label: "筛选：全部", Run: func(m *Model) tea.Cmd { m.clipboardKind = ""; m.refreshClipboardView(); return nil }},
			Action{Label: "筛选：文本", Run: func(m *Model) tea.Cmd { m.clipboardKind = "text"; m.refreshClipboardView(); return nil }},
			Action{Label: "筛选：图片", Run: func(m *Model) tea.Cmd { m.clipboardKind = "image"; m.refreshClipboardView(); return nil }},
			Action{Label: "清空全部", Destructive: true, Run: func(m *Model) tea.Cmd {
				if m.store == nil {
					return nil
				}
				removed, err := m.store.ClearClipboard()
				if err != nil {
					m.setStatusErr(err)
					return nil
				}
				for _, p := range removed {
					if p != "" {
						_ = os.Remove(p)
					}
				}
				m.clipItems = nil
				m.buildClipboardCandidates()
				m.refreshClipboardView()
				m.statusInfo = "已清空剪贴板历史"
				return nil
			}},
		)
		out = append(out, Candidate{
			Key:       fmt.Sprintf("clip:%d", item.ID),
			Title:     title,
			Subtitle:  subtitle,
			Preview:   preview,
			ImagePath: imagePath,
			Texts:     texts,
			Weight:    1.0,
			Actions:   actions,
		})
	}
	m.clipCands = out
}

func (m *Model) buildFileCandidates() {
	out := make([]Candidate, 0, len(m.fileResults))
	for _, f := range m.fileResults {
		f := f
		preview := fmt.Sprintf("路径: %s\n大小: %s\n修改时间: %s", f.Path, files.FormatSize(f.Size), f.ModTime.Local().Format("2006-01-02 15:04:05"))
		out = append(out, Candidate{
			Key:      "file:" + f.Path,
			Title:    f.Name,
			Subtitle: f.Path,
			Preview:  preview,
			Texts:    []string{f.Name, f.Path, "file", "文件"},
			Weight:   1.0,
			Actions: []Action{
				{Label: "打开", Track: true, Run: func(m *Model) tea.Cmd { return m.runFileOpen(f) }},
				{Label: "在 Finder 中显示", Run: func(m *Model) tea.Cmd { return m.runFileReveal(f) }},
				{Label: "复制路径", Track: true, Run: func(m *Model) tea.Cmd { return m.copyTextCmd(f.Path) }},
				{Label: "用指定应用打开…", Run: func(m *Model) tea.Cmd { return m.openAppPicker(f) }},
			},
		})
	}
	m.fileCands = out
}

func emojiCandidateKey(e emoji.Entry) string {
	return "emoji:" + e.Emoji + ":" + e.LabelEN
}

func (m *Model) buildEmojiCandidates() {
	if m.emojiLib == nil {
		m.emojiCands = nil
		m.emojiByKey = nil
		return
	}
	entries := m.emojiLib.Search("")
	out := make([]Candidate, 0, len(entries))
	byKey := make(map[string]Candidate, len(entries))
	for _, e := range entries {
		e := e
		title := e.Title()
		tags := strings.Join(e.Tags, " ")
		preview := fmt.Sprintf("%s\n%s\n\n%s", e.Emoji, title, strings.Join(e.Tags, ", "))
		key := emojiCandidateKey(e)
		cand := Candidate{
			Key:      key,
			Title:    title,
			Subtitle: strings.Join(firstN(e.Tags, 6), " "),
			Preview:  preview,
			Texts:    []string{e.Emoji, e.LabelZH, e.LabelEN, title, tags, "emoji"},
			Weight:   1.0,
			Actions: []Action{{
				Label: "复制", Track: true,
				Run: func(m *Model) tea.Cmd { return m.copyTextCmd(e.Emoji) },
			}},
		}
		out = append(out, cand)
		byKey[key] = cand
	}
	m.emojiCands = out
	m.emojiByKey = byKey
}

func (m *Model) buildLOCandidates() {
	out := make([]Candidate, 0, len(m.loServers))
	for _, s := range m.loServers {
		s := s
		title := fmt.Sprintf(":%d  %s", s.Port, s.AppName())
		subtitle := s.RepoLabel()
		if up := s.Uptime(); up != "" {
			subtitle += " · " + up
		}
		if s.IsCurrent {
			subtitle += " · 当前仓库"
		}
		preview := loPreview(s)
		texts := []string{
			fmt.Sprintf(":%d", s.Port), fmt.Sprintf("%d", s.Port), s.AppName(), s.Process,
			s.RepoLabel(), s.OpenURL(), "lo", "端口", "端口映射", "dev server",
		}
		if s.Framework != nil {
			texts = append(texts, *s.Framework)
		}
		if s.Branch != nil {
			texts = append(texts, *s.Branch)
		}
		if s.Cwd != nil {
			texts = append(texts, *s.Cwd)
		}
		port := s.Port
		url := s.OpenURL()
		out = append(out, Candidate{
			Key:      fmt.Sprintf("lo:%d:%d", s.PID, s.Port),
			Title:    title,
			Subtitle: subtitle,
			Preview:  preview,
			Texts:    texts,
			Weight:   1.0,
			Actions: []Action{
				{Label: "打开", Track: true, Run: func(m *Model) tea.Cmd { return m.openURLCommand(url) }},
				{Label: "Kill", Track: true, Run: func(m *Model) tea.Cmd { return m.loKillCommand(port, false) }},
				{Label: "Force Kill", Track: true, Run: func(m *Model) tea.Cmd { return m.loKillCommand(port, true) }},
				{Label: "复制 URL", Track: true, Run: func(m *Model) tea.Cmd { return m.copyTextCmd(url) }},
			},
		})
	}
	m.loCands = out
}

func loPreview(s integrations.LoServer) string {
	var b strings.Builder
	fmt.Fprintf(&b, "URL: %s\nPID: %d  ·  %s", s.OpenURL(), s.PID, s.Process)
	if s.Framework != nil && *s.Framework != "" && *s.Framework != s.Process {
		fmt.Fprintf(&b, " (framework: %s)", *s.Framework)
	}
	fmt.Fprintf(&b, "\n仓库: %s", s.RepoLabel())
	if s.Branch != nil && *s.Branch != "" && (s.Worktree == nil || !s.Worktree.IsWorktree) {
		fmt.Fprintf(&b, "\n分支: %s", *s.Branch)
	}
	if s.Worktree != nil && s.Worktree.IsWorktree {
		name := ""
		if s.Worktree.Name != nil {
			name = *s.Worktree.Name
		}
		path := ""
		if s.Worktree.Path != nil {
			path = *s.Worktree.Path
		}
		fmt.Fprintf(&b, "\nWorktree: %s (%s)", name, path)
	}
	if s.Cwd != nil && *s.Cwd != "" {
		fmt.Fprintf(&b, "\n目录: %s", *s.Cwd)
	}
	if up := s.Uptime(); up != "" {
		fmt.Fprintf(&b, "\n运行时长: %s", up)
	}
	if s.IsCurrent {
		b.WriteString("\n当前仓库: 是")
	}
	b.WriteString("\n\n回车打开 · 操作面板可 Kill / Force Kill / 复制 URL")
	return b.String()
}

func findRunning(app apps.App, running []apps.RunningApp) (apps.RunningApp, bool) {
	for _, r := range running {
		if app.BundleID != "" && r.BundleID != "" && app.BundleID == r.BundleID {
			return r, true
		}
		if app.Path != "" && r.Path != "" && filepath.Clean(app.Path) == filepath.Clean(r.Path) {
			return r, true
		}
	}
	return apps.RunningApp{}, false
}

func (m *Model) reloadClipboard() {
	if m.store != nil {
		if items, err := m.store.ListClipboard("", 0); err == nil {
			m.clipItems = items
		}
	}
	m.buildClipboardCandidates()
}

func (m *Model) refreshClipboardView() {
	m.reloadClipboard()
	if m.mode == ModeClipboard {
		m.rebuildCandidates()
		m.recomputeRanked()
	}
}

func (m *Model) ensureEmoji() {
	if m.emojiLib != nil {
		return
	}
	lib, err := emoji.Load(m.cfg.Emoji.Aliases)
	if err != nil {
		m.setStatusErr(err)
		return
	}
	m.emojiLib = lib
	m.buildEmojiCandidates()
}

func (m *Model) updatePicker() {
	p := m.picker
	if p == nil {
		return
	}
	q := strings.TrimSpace(p.Input.Value())
	fc := make([]fuzzy.Candidate, len(m.apps))
	for i, app := range m.apps {
		title := firstNonEmpty(app.DisplayName, app.Name)
		texts := append([]string{title}, app.Names...)
		fc[i] = fuzzy.Candidate{Key: app.Path, Texts: texts, Weight: 1, Order: i, Target: i}
	}
	ranked := fuzzy.Rank(q, fc, m.now())
	list := make([]apps.App, 0, len(ranked))
	for _, r := range ranked {
		if idx, ok := r.Candidate.Target.(int); ok && idx >= 0 && idx < len(m.apps) {
			list = append(list, m.apps[idx])
		}
	}
	p.Apps = list
	if p.Selected >= len(p.Apps) {
		p.Selected = len(p.Apps) - 1
	}
	if p.Selected < 0 {
		p.Selected = 0
	}
}

func (m *Model) bumpUsage(key string) {
	if key == "" {
		return
	}
	now := m.now()
	u := m.usage[key]
	u.Count++
	u.LastUsedAt = now
	m.usage[key] = u
	if m.store != nil {
		_ = m.store.BumpUsage(key, now)
	}
}

func (m *Model) setStatusErr(err error) {
	if err == nil {
		return
	}
	m.statusErr = err.Error()
	m.statusInfo = ""
}

func (m *Model) setStatusInfo(info string) {
	m.statusInfo = info
	m.statusErr = ""
}

func clipTextPreview(text string) string {
	oneLine := strings.Join(strings.Fields(text), " ")
	if oneLine == "" {
		return "(空文本)"
	}
	runes := []rune(oneLine)
	if len(runes) > 80 {
		return string(runes[:80]) + "…"
	}
	return oneLine
}

func kindLabel(kind string) string {
	if kind == "image" {
		return "图片"
	}
	return "文本"
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func firstN(values []string, n int) []string {
	if len(values) <= n {
		return values
	}
	return values[:n]
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
