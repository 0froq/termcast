package tui

import (
	"context"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"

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
	"github.com/0froq/termcast/internal/og"
	"github.com/0froq/termcast/internal/ooresolve"
	"github.com/0froq/termcast/internal/paths"
	"github.com/0froq/termcast/internal/plugins"
	"github.com/0froq/termcast/internal/scripts"
	"github.com/0froq/termcast/internal/snippets"
	"github.com/0froq/termcast/internal/store"
	"github.com/0froq/termcast/internal/syscmd"
	"github.com/trimwork/oo/local"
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
	ModeShell
	ModePlugin
	ModePin
)

// Candidate is one row in the TUI list.
type Candidate struct {
	Key          string
	Title        string
	Subtitle     string
	Preview      string
	ImagePath    string
	URL          string
	Texts        []string
	Keywords     []string
	Weight       float64
	Order        int
	Running      bool
	BundleID     string
	PluginID     string
	PluginItemID string
	Actions      []Action
}

// Action is one entry in the Action Panel. Run receives the live model copy so
// it can set status messages and return the next command.
type Action struct {
	Label       string
	Confirm     string
	Destructive bool
	Track       bool
	Rerank      bool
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
	Kind     string // snippet | script | plugin
	Snippet  snippets.Snippet
	Script   scripts.Script
	Labels   []string
	Defaults []string
	Values   []string
	Index    int
	Input    textinput.Model

	PluginID          string
	PluginItemID      string
	PluginActionID    string
	PluginActionLabel string
	PluginItemTitle   string
	PluginParamNames  []string
}

type confirmState struct {
	CandidateKey string
	Title        string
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
	Shell      string
	Pasteboard clipboard.Pasteboard
	Runner     executil.Runner
	Now        func() time.Time
	Inline     bool
}

type Model struct {
	cfg            config.Config
	store          *store.Store
	cwd            string
	shell          string
	shellSession   *shellSession
	shellScroll    int
	pb             clipboard.Pasteboard
	runner         executil.Runner
	nowFn          func() time.Time
	inline         bool
	renderedHeight int
	cursorX        int
	cursorY        int
	cursorOK       bool

	width, height         int
	cellWidth, cellHeight int
	input                 textinput.Model
	inputSelected         bool
	selectOnFocus         bool
	mode                  Mode
	query                 string
	selected              int

	imageCache        map[string]image.Image
	imageMiss         map[string]bool
	iconCache         map[string]image.Image
	iconMiss          map[string]bool
	imageSupportKnown bool
	imageEpoch        int

	candidates []Candidate
	results    []Candidate

	apps          []apps.App
	running       []apps.RunningApp
	appCandidates []Candidate
	needAppScan   bool
	scanAppsFn    func() ([]apps.App, error)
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
	ooPlan        ooresolve.Plan
	ooQuery       string
	ooSeq         int
	ooDisabled    bool
	pingSeq       int
	ooResolver    *ooresolve.Resolver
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
	favorites     map[string]bool
	statusErr     string
	statusInfo    string

	actionMode      bool
	actionOwner     Candidate
	actionOwnerText string

	lastListClickKey string
	lastListClickAt  time.Time

	actionPanel bool
	actionIndex int
	actionCand  Candidate
	actionInput textinput.Model
	confirm     *confirmState
	prompt      *promptState
	output      *outputState
	picker      *pickerState

	pluginMgr           *plugins.Manager
	pluginManifests     []plugins.Manifest
	pluginByID          map[string]plugins.Manifest
	pluginPrefixes      map[string]string
	pluginCands         map[string][]Candidate
	pluginErrByID       map[string]string
	pluginPreviewDone   map[string]bool
	pluginViewID        string
	pluginSeq           int
	pluginQueryCancel   context.CancelFunc
	pluginPreviewSeq    int
	pluginPreviewCancel context.CancelFunc
	pluginLoading       bool

	ogDir           string
	ogFetch         func(context.Context, string) ([]byte, error)
	ogPreviewSeq    int
	ogPreviewCancel context.CancelFunc
	ogPreviewDone   map[string]bool
	ogLoading       map[string]bool
}

func New(opts Options) *Model {
	cfg := opts.Config
	if cfg.Keys.ActionPanel == "" || cfg.Keys.Quit == "" {
		def := config.Default()
		if cfg.Prefixes == (config.PrefixesConfig{}) {
			cfg.Prefixes = def.Prefixes
		}
		if cfg.Keys.ActionPanel == "" {
			cfg.Keys.ActionPanel = def.Keys.ActionPanel
		}
		if cfg.Keys.Quit == "" {
			cfg.Keys.Quit = def.Keys.Quit
		}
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
	shell := strings.TrimSpace(opts.Shell)
	if shell == "" {
		shell = strings.TrimSpace(os.Getenv("SHELL"))
	}
	if shell == "" {
		shell = "zsh"
	}

	m := &Model{
		cfg:        cfg,
		store:      opts.Store,
		cwd:        cwd,
		shell:      shell,
		pb:         pb,
		runner:     runner,
		nowFn:      nowFn,
		inline:     opts.Inline,
		mode:       ModeRoot,
		usage:      map[string]store.Usage{},
		favorites:  map[string]bool{},
		rates:      map[string]float64{},
		cellWidth:  defaultCellWidth,
		cellHeight: defaultCellHeight,
		imageCache: map[string]image.Image{},
		imageMiss:  map[string]bool{},
		iconCache:  map[string]image.Image{},
		iconMiss:   map[string]bool{},
		fileSearcher: files.New(files.Options{
			Sources:  cfg.Files.Sources,
			ScanDirs: cfg.Files.ScanDirs,
			Limit:    80,
		}),
	}
	m.input = newInput(m.placeholderFor(ModeRoot))
	m.ogDir, _ = paths.OGImagesDir()
	if strings.TrimSpace(cfg.Integrations.OO) != "" {
		m.ooResolver = &ooresolve.Resolver{
			Cwd:   cwd,
			Local: &local.Client{Command: cfg.Integrations.LO, Dir: cwd},
		}
	}
	m.loClient = integrations.NewLO(cfg.Integrations.LO, cwd, integrations.OSRun)

	if opts.Store != nil {
		if u, err := m.store.GetUsage(); err == nil && u != nil {
			m.usage = u
		}
		if favs, err := m.store.ListFavorites(); err == nil && favs != nil {
			m.favorites = favs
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
	m.loadPlugins()
	m.buildAppCandidates()
	m.sysCandidates = buildSysCandidates()
	m.buildSnippetCandidates()
	m.buildScriptCandidates()
	m.buildClipboardCandidates()
	return m
}

func newInput(placeholder string) textinput.Model {
	ti := textinput.New()
	ti.Prompt = ""
	ti.Placeholder = placeholder
	ti.CharLimit = 512
	ti.SetWidth(72)
	return ti
}

func inputTextWidth(width int) int {
	if width <= 0 {
		width = 80
	}
	return maxInt(10, width-8)
}

func (m *Model) Init() tea.Cmd {
	focus := m.input.Focus()
	cmds := []tea.Cmd{focus, tea.RequestBackgroundColor, tea.RequestImageSupport, m.pingDaemonCmd(), m.loadRunningAppsCmd()}
	if m.needAppScan {
		cmds = append(cmds, m.scanAppsCmd())
	}
	return tea.Batch(cmds...)
}

func (m *Model) now() time.Time { return m.nowFn() }

func (m *Model) placeholderFor(mode Mode) string {
	switch mode {
	case ModeApps:
		return "Search applications…"
	case ModeSystem:
		return "Search system commands…"
	case ModeSnippets:
		return "Search snippets…"
	case ModeScripts:
		return "Search script commands…"
	case ModeClipboard:
		return "Search clipboard history…"
	case ModeFiles:
		return "Search files (2+ characters)…"
	case ModeEmoji:
		return "Search emoji by keyword…"
	case ModeLO:
		return "Filter ports, frameworks or repositories…"
	case ModeShell:
		return "Type a shell command…"
	case ModePlugin:
		return m.pluginPlaceholder()
	case ModePin:
		return "Search entries to pin…"
	default:
		return "Search apps, commands, snippets, calculations, or oo targets…"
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
		{m.cfg.Prefixes.Shell, ModeShell},
		{m.cfg.Prefixes.Pin, ModePin},
	}
}

func (m *Model) matchPrefix(value string) (Mode, string, bool) {
	if m.shellPrefix() == " " && strings.HasPrefix(value, " ") {
		return ModeShell, strings.TrimSpace(value), true
	}
	space := strings.IndexByte(value, ' ')
	if space < 0 {
		return ModeRoot, "", false
	}
	token := strings.ToLower(value[:space])
	for _, entry := range m.prefixEntries() {
		p := strings.ToLower(strings.TrimSpace(entry.prefix))
		if p != "" && token == p {
			return entry.mode, strings.TrimSpace(value[space+1:]), true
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
	if m.mode == ModeClipboard && !m.actionMode {
		m.recomputeClipboard()
		return
	}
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
	decorated := make([]Candidate, len(m.candidates))
	now := m.now()
	for i, c := range m.candidates {
		aliases := m.aliasesFor(c)
		contextTerm, contextBoost := m.contextMatch(c, aliases)
		c.Preview = annotatePreview(c.Preview, aliases, contextTerm, contextBoost)
		decorated[i] = c
		u := m.usage[c.Key]
		fc[i] = fuzzy.Candidate{
			Key:          c.Key,
			Texts:        searchableTexts(c.Texts, c.BundleID, m.query),
			Aliases:      aliases,
			AliasBoost:   m.cfg.Ranking.AliasBoost,
			ContextBoost: contextBoost,
			Keywords:     c.Keywords,
			Weight:       c.Weight,
			Pinned:       m.favorites[c.Key],
			Usage:        u.Count,
			LastUsed:     u.LastUsedAt,
			Order:        i,
			Target:       i,
		}
	}
	ranked := fuzzy.Rank(m.query, fc, now)
	out := make([]Candidate, 0, len(ranked))
	for _, r := range ranked {
		if idx, ok := r.Candidate.Target.(int); ok && idx >= 0 && idx < len(decorated) {
			out = append(out, decorated[idx])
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

// recomputeClipboard filters the clipboard list by the query while keeping
// the store's chronological order (pinned first, then most recent first).
// Usage and favorite boosts must not reorder clipboard history.
func (m *Model) recomputeClipboard() {
	if len(m.candidates) == 0 {
		m.results = nil
		m.selected = 0
		return
	}
	matched := m.candidates
	if strings.TrimSpace(m.query) != "" {
		fc := make([]fuzzy.Candidate, len(m.candidates))
		for i, c := range m.candidates {
			fc[i] = fuzzy.Candidate{
				Key:      c.Key,
				Texts:    searchableTexts(c.Texts, c.BundleID, m.query),
				Keywords: c.Keywords,
				Target:   i,
			}
		}
		ranked := fuzzy.Rank(m.query, fc, m.now())
		hit := make([]bool, len(m.candidates))
		for _, r := range ranked {
			if idx, ok := r.Candidate.Target.(int); ok && idx >= 0 && idx < len(hit) {
				hit[idx] = true
			}
		}
		matched = make([]Candidate, 0, len(ranked))
		for i, c := range m.candidates {
			if hit[i] {
				matched = append(matched, c)
			}
		}
	}
	m.results = matched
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

func (m *Model) rootCandidates() []Candidate {
	var out []Candidate
	out = m.appendCandidates(out, m.prefixCandidates())
	out = m.appendCandidates(out, m.pluginPrefixCandidates())
	out = m.appendCandidates(out, m.appCandidates)
	out = m.appendCandidates(out, m.sysCandidates)
	out = m.appendCandidates(out, m.snippetCands)
	out = m.appendCandidates(out, m.scriptCands)
	out = m.appendCandidates(out, m.dynamicCandidates())
	out = m.appendCandidates(out, m.pluginRootCandidates())
	return out
}

func (m *Model) rebuildCandidates() {
	if m.actionMode {
		m.candidates = m.actionCandidates()
		return
	}
	var out []Candidate
	switch m.mode {
	case ModeRoot, ModePin:
		out = m.rootCandidates()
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
	case ModePlugin:
		out = m.appendCandidates(out, m.pluginCands[m.pluginViewID])
	}
	m.candidates = out
}

func prefixDescription(mode Mode) (string, string) {
	switch mode {
	case ModeApps:
		return "Applications", "应用"
	case ModeSystem:
		return "System commands", "系统命令"
	case ModeSnippets:
		return "Snippets", "片段"
	case ModeScripts:
		return "Script commands", "脚本命令"
	case ModeClipboard:
		return "Clipboard history", "剪贴板历史"
	case ModeFiles:
		return "File search", "文件搜索"
	case ModeEmoji:
		return "Emoji", "表情"
	case ModeLO:
		return "Local dev servers", "本地开发服务"
	case ModeShell:
		return "Shell session", "Shell 会话"
	case ModePin:
		return "Pin entries", "固定条目"
	default:
		return "View", "视图"
	}
}

func (m *Model) prefixCandidates() []Candidate {
	out := make([]Candidate, 0, 8)
	for _, entry := range m.prefixEntries() {
		prefix := strings.TrimSpace(entry.prefix)
		if prefix == "" {
			continue
		}
		desc, zh := prefixDescription(entry.mode)
		mode := entry.mode
		preview := fmt.Sprintf("Open the %s view.\n\nPrefix: %s (type it followed by a space at the start of the query)", desc, prefix)
		out = append(out, Candidate{
			Key:      "prefix:" + strings.ToLower(prefix),
			Title:    prefix,
			Subtitle: desc,
			Preview:  preview,
			Texts:    []string{prefix},
			Keywords: []string{desc, zh},
			Weight:   0.9,
			Actions: []Action{{
				Label: "Open View",
				Run:   func(m *Model) tea.Cmd { return m.switchMode(mode, "") },
			}},
		})
	}
	return out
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
			Subtitle: "Calculator  ·  Enter to copy",
			Preview:  q + " = " + res,
			Texts:    []string{q, res, "calc", "calculator", "计算器"},
			Weight:   1.25,
			Actions: []Action{{
				Label: "Copy Result", Track: true,
				Run: func(m *Model) tea.Cmd { return m.copyTextCmd(res) },
			}},
		})
	}
	if r, ok := convert.Currency(q, m.cfg.Currency.Primary, m.cfg.Currency.Secondary, m.rates, m.ratesAt); ok {
		title, preview, copyText := r.Title, r.Preview, r.CopyText
		out = append(out, Candidate{
			Key:      "currency:" + q,
			Title:    title,
			Subtitle: "Currency  ·  Enter to copy",
			Preview:  preview,
			Texts:    []string{q, title, "currency", "fx", "汇率"},
			Weight:   1.2,
			Actions: []Action{{
				Label: "Copy Result", Track: true,
				Run: func(m *Model) tea.Cmd { return m.copyTextCmd(copyText) },
			}},
		})
	}
	for i, r := range convert.Units(q) {
		title, preview, copyText := r.Title, r.Preview, r.CopyText
		out = append(out, Candidate{
			Key:      fmt.Sprintf("unit:%s:%d", q, i),
			Title:    title,
			Subtitle: "Unit conversion  ·  Enter to copy",
			Preview:  preview,
			Texts:    []string{q, title, "unit", "conversion", "单位"},
			Weight:   1.2,
			Actions: []Action{{
				Label: "Copy Result", Track: true,
				Run: func(m *Model) tea.Cmd { return m.copyTextCmd(copyText) },
			}},
		})
	}
	if r, ok := convert.TimeDate(q, m.now(), time.Local); ok {
		title, preview, copyText := r.Title, r.Preview, r.CopyText
		out = append(out, Candidate{
			Key:      "time:" + q,
			Title:    title,
			Subtitle: "Time & date  ·  Enter to copy",
			Preview:  preview,
			Texts:    []string{q, title, "time", "date", "时间", "日期"},
			Weight:   1.15,
			Actions: []Action{{
				Label: "Copy Result", Track: true,
				Run: func(m *Model) tea.Cmd { return m.copyTextCmd(copyText) },
			}},
		})
	}
	out = append(out, m.ooCandidates(q)...)
	return out
}

func (m *Model) ooCandidates(q string) []Candidate {
	if m.ooQuery != q || m.ooPlan.Rule == "" {
		return nil
	}
	plan := m.ooPlan
	if len(plan.Target.Choices) > 0 {
		out := make([]Candidate, 0, len(plan.Target.Choices))
		for i, choice := range plan.Target.Choices {
			chosen := plan
			chosen.Target.Choices = nil
			chosen.Target.URL = choice.URL
			chosen.Display = choice.URL
			preview := fmt.Sprintf("Resolved by oo (%s)\nTarget: %s\nServer: %s\nHandler: %s\n\nPress Enter to open", plan.Rule, choice.URL, choice.Label, plan.Handler)
			out = append(out, Candidate{
				Key:      fmt.Sprintf("oo:%d", i),
				Title:    choice.URL,
				Subtitle: "oo  ·  " + plan.Rule + "  ·  Enter to open",
				Preview:  preview,
				Texts:    []string{q, choice.URL, choice.Label, "oo", plan.Rule},
				Weight:   0.9,
				Actions: []Action{{
					Label: "Open", Track: true,
					Run: func(m *Model) tea.Cmd { return m.runOOOpen(chosen) },
				}},
			})
		}
		return out
	}
	target, input := m.ooTarget, q
	subtitle := "oo  ·  Enter to open"
	if plan.Rule != "" {
		subtitle = "oo  ·  " + plan.Rule + "  ·  Enter to open"
	}
	preview := fmt.Sprintf("Resolved by oo (%s)\nTarget: %s\nHandler: %s\n\nPress Enter to open", plan.Rule, target, plan.Handler)
	action := Action{
		Label: "Open", Track: true,
		Run: func(m *Model) tea.Cmd { return m.runOOOpen(plan) },
	}
	if plan.Handler == "cmd" {
		subtitle = "oo  ·  " + plan.Rule + "  ·  Enter to run"
		preview += "\n\n⚠ This command rule asks for confirmation"
		action.Label = "Run"
		action.Destructive = true
		action.Confirm = "Run rule " + plan.Rule + ": " + target
	}
	return []Candidate{{
		Key:      "oo",
		Title:    target,
		Subtitle: subtitle,
		Preview:  preview,
		Texts:    []string{input, target, "oo", plan.Rule},
		Weight:   0.9,
		Actions:  []Action{action},
	}}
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
		var previewLines []string
		if app.BundleID != "" {
			previewLines = append(previewLines, "Bundle ID: "+app.BundleID)
		}
		if app.Path != "" {
			previewLines = append(previewLines, "Path: "+app.Path)
		}
		preview := strings.Join(previewLines, "\n")
		texts := appBaseTexts(app, title)
		actions := []Action{{
			Label: "Open", Track: true,
			Run: func(m *Model) tea.Cmd { return m.runAppOpen(app) },
		}}
		if isRunning {
			pid := running.PID
			actions = append(actions,
				Action{Label: "Quit", Track: true, Run: func(m *Model) tea.Cmd { return m.runAppQuit(pid, false) }},
				Action{Label: "Force Quit", Track: true, Run: func(m *Model) tea.Cmd { return m.runAppQuit(pid, true) }},
			)
		}
		actions = append(actions, Action{Label: "Reveal in Finder", Run: func(m *Model) tea.Cmd { return m.runAppReveal(app) }})
		out = append(out, Candidate{
			Key:      "app:" + app.Path,
			Title:    title,
			Preview:  preview,
			Texts:    texts,
			Keywords: []string{"app", "application", "应用"},
			Weight:   1.0,
			Running:  isRunning,
			BundleID: app.BundleID,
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
			preview += "\n\n⚠ This action asks for confirmation"
		}
		if cmd.Hint != "" {
			preview += "\n\nHint: " + cmd.Hint
		}
		texts := append([]string{cmd.Title, cmd.Description, cmd.ID}, cmd.Keywords...)
		out = append(out, Candidate{
			Key:      "sys:" + cmd.ID,
			Title:    cmd.Title,
			Subtitle: cmd.Description,
			Preview:  preview,
			Texts:    texts,
			Keywords: []string{"system", "command", "系统命令"},
			Weight:   0.8,
			Actions: []Action{{
				Label: "Run", Confirm: cmd.Title, Track: true, Destructive: cmd.Destructive,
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
		texts := append([]string{s.Title, s.Description}, s.Keywords...)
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
			Keywords: []string{"snippet", "片段"},
			Weight:   0.9,
			Actions: []Action{{
				Label: "Copy Expanded", Track: true,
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
			subtitle = "Script  ·  " + s.Mode
		}
		var p strings.Builder
		if s.Description != "" {
			p.WriteString(s.Description + "\n\n")
		}
		fmt.Fprintf(&p, "Mode: %s\nPath: %s", s.Mode, s.Path)
		if len(s.Arguments) > 0 {
			p.WriteString("\nArguments:")
			for i, a := range s.Arguments {
				fmt.Fprintf(&p, "\n  %d. %s", i+1, firstNonEmpty(a.Placeholder, fmt.Sprintf("Argument %d", i+1)))
			}
		}
		texts := []string{s.Title, s.Description, s.Path}
		for _, a := range s.Arguments {
			texts = append(texts, a.Placeholder)
		}
		out = append(out, Candidate{
			Key:      "script:" + s.Path,
			Title:    title,
			Subtitle: subtitle,
			Preview:  p.String(),
			Texts:    texts,
			Keywords: []string{"script", "脚本"},
			Weight:   0.9,
			Actions: []Action{{
				Label: "Run", Track: true,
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
		source := firstNonEmpty(item.SourceApp, "Unknown source")
		when := item.LastCopiedAt.Local().Format("Jan 2 15:04")
		var title, subtitle, preview string
		imagePath := ""
		linkURL := ""
		var texts, keywords []string
		if item.Kind == "image" {
			imagePath = item.ImagePath
			format := strings.ToUpper(firstNonEmpty(item.ImageFormat, "PNG"))
			size := files.FormatSize(item.ByteSize)
			title = fmt.Sprintf("Image  %d×%d  ·  %s  ·  %s", item.Width, item.Height, format, size)
			preview = fmt.Sprintf("Dimensions: %d×%d\nFormat: %s\nSize: %s\nSource: %s\nCopied: %s\nPath: %s",
				item.Width, item.Height, format, size, source, item.LastCopiedAt.Local().Format("2006-01-02 15:04"), item.ImagePath)
			texts = []string{title, strings.ToLower(item.ImageFormat), source}
			keywords = []string{"image", "图片"}
		} else {
			title = clipTextPreview(item.Text)
			preview = item.Text
			if u, ok := og.ExtractURL(item.Text); ok {
				linkURL = u
				imagePath = m.cachedOGPath(u)
			}
			texts = []string{item.Text, source}
			keywords = []string{"clipboard", "text", "文本"}
		}
		pin := ""
		if item.Pinned {
			pin = "Pinned · "
		}
		subtitle = fmt.Sprintf("%s%s · %s · %s", pin, kindLabel(item.Kind), source, when)
		texts = append(texts, subtitle)

		touch := func(m *Model) {
			if m.store != nil {
				_ = m.store.TouchClipboard(item.ID, m.now())
			}
		}
		pasteAction := func(m *Model) tea.Cmd {
			touch(m)
			return m.pasteIntoFocusedInput(item.Kind, item.Text, item.ImagePath)
		}
		copyAction := func(m *Model) tea.Cmd {
			touch(m)
			var cmd tea.Cmd
			if item.Kind == "image" {
				cmd = m.copyImageToClipboard(item.ImagePath, false)
			} else {
				cmd = m.copyTextCmd(item.Text)
			}
			if cmd != nil || m.statusErr != "" {
				return cmd
			}
			return m.hideAfterClipboardPick()
		}
		pinLabel := "Pin"
		if item.Pinned {
			pinLabel = "Unpin"
		}
		actions := []Action{
			{Label: "Paste", Track: true, Run: pasteAction},
			{Label: "Copy", Track: true, Run: copyAction},
			{Label: pinLabel, Run: func(m *Model) tea.Cmd {
				if m.store == nil {
					return nil
				}
				if err := m.store.SetClipboardPinned(item.ID, !item.Pinned); err != nil {
					m.setStatusErr(err)
					return nil
				}
				return m.refreshClipboardView()
			}},
			{Label: "Delete", Run: func(m *Model) tea.Cmd {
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
				return m.refreshClipboardView()
			}},
		}
		if item.Kind == "image" {
			actions = append(actions, Action{Label: "Quick Look", Run: func(m *Model) tea.Cmd { return quickLookCmd(item.ImagePath) }})
		}
		actions = append(actions,
			Action{Label: "Filter: All", Run: func(m *Model) tea.Cmd { m.clipboardKind = ""; return m.refreshClipboardView() }},
			Action{Label: "Filter: Text", Run: func(m *Model) tea.Cmd { m.clipboardKind = "text"; return m.refreshClipboardView() }},
			Action{Label: "Filter: Images", Run: func(m *Model) tea.Cmd { m.clipboardKind = "image"; return m.refreshClipboardView() }},
			Action{Label: "Clear All", Destructive: true, Run: func(m *Model) tea.Cmd {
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
				cmd := m.refreshClipboardView()
				m.statusInfo = "Clipboard history cleared"
				return cmd
			}},
		)
		out = append(out, Candidate{
			Key:       fmt.Sprintf("clip:%d", item.ID),
			Title:     title,
			Subtitle:  subtitle,
			Preview:   preview,
			ImagePath: imagePath,
			URL:       linkURL,
			Texts:     texts,
			Keywords:  keywords,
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
		preview := fmt.Sprintf("Path: %s\nSize: %s\nModified: %s", f.Path, files.FormatSize(f.Size), f.ModTime.Local().Format("2006-01-02 15:04:05"))
		out = append(out, Candidate{
			Key:      "file:" + f.Path,
			Title:    f.Name,
			Subtitle: f.Path,
			Preview:  preview,
			Texts:    []string{f.Name, f.Path},
			Keywords: []string{"file", "文件"},
			Weight:   1.0,
			Actions: []Action{
				{Label: "Open", Track: true, Run: func(m *Model) tea.Cmd { return m.runFileOpen(f) }},
				{Label: "Reveal in Finder", Run: func(m *Model) tea.Cmd { return m.runFileReveal(f) }},
				{Label: "Copy Path", Track: true, Run: func(m *Model) tea.Cmd { return m.copyTextCmd(f.Path) }},
				{Label: "Open With…", Run: func(m *Model) tea.Cmd { return m.openAppPicker(f) }},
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
		preview := title
		if e.LabelZH != "" {
			preview += "\nChinese: " + e.LabelZH
		}
		preview += "\n\n" + strings.Join(e.Tags, ", ")
		key := emojiCandidateKey(e)
		cand := Candidate{
			Key:      key,
			Title:    title,
			Subtitle: strings.Join(firstN(e.Tags, 6), " "),
			Preview:  preview,
			Texts:    []string{e.Emoji, e.LabelZH, e.LabelEN, title, tags},
			Keywords: []string{"emoji"},
			Weight:   1.0,
			Actions: []Action{{
				Label: "Copy", Track: true,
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
	servers := append([]integrations.LoServer(nil), m.loServers...)
	sort.SliceStable(servers, func(i, j int) bool {
		return servers[i].IsCurrent && !servers[j].IsCurrent
	})
	portCount := make(map[int]int, len(servers))
	for _, s := range servers {
		portCount[s.Port]++
	}
	out := make([]Candidate, 0, len(servers))
	for _, s := range servers {
		s := s
		title := fmt.Sprintf(":%d  %s", s.Port, s.AppName())
		if portCount[s.Port] > 1 {
			if host := s.HostLabel(); host != "" {
				title += "  ·  " + host
			}
		}
		subtitle := s.RepoLabel()
		if up := s.Uptime(); up != "" {
			subtitle += " · " + up
		}
		if s.IsCurrent {
			subtitle += " · Current repo"
		}
		preview := loPreview(s)
		texts := []string{
			fmt.Sprintf(":%d", s.Port), fmt.Sprintf("%d", s.Port), s.AppName(), s.Process,
			s.RepoLabel(), s.OpenURL(), s.HostLabel(),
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
		port, pid := s.Port, s.PID
		url := s.OpenURL()
		out = append(out, Candidate{
			Key:      fmt.Sprintf("lo:%d:%d", s.PID, s.Port),
			Title:    title,
			Subtitle: subtitle,
			Preview:  preview,
			Texts:    texts,
			Keywords: []string{"lo", "port", "ports", "dev server", "端口"},
			Weight:   1.0,
			Actions: []Action{
				{Label: "Open", Track: true, Run: func(m *Model) tea.Cmd { return m.openURLCommand(url) }},
				{Label: "Kill", Track: true, Run: func(m *Model) tea.Cmd { return m.loKillCommand(pid, port, false) }},
				{Label: "Force Kill", Track: true, Run: func(m *Model) tea.Cmd { return m.loKillCommand(pid, port, true) }},
				{Label: "Copy URL", Track: true, Run: func(m *Model) tea.Cmd { return m.copyTextCmd(url) }},
			},
		})
	}
	m.loCands = out
}

func loPreview(s integrations.LoServer) string {
	var b strings.Builder
	fmt.Fprintf(&b, "URL: %s", s.OpenURL())
	if host := s.HostLabel(); host != "" {
		fmt.Fprintf(&b, "\nHost: %s", host)
	}
	fmt.Fprintf(&b, "\nPID: %d  ·  %s", s.PID, s.Process)
	if s.Framework != nil && *s.Framework != "" && *s.Framework != s.Process {
		fmt.Fprintf(&b, " (framework: %s)", *s.Framework)
	}
	fmt.Fprintf(&b, "\nRepository: %s", s.RepoLabel())
	if s.Branch != nil && *s.Branch != "" && (s.Worktree == nil || !s.Worktree.IsWorktree) {
		fmt.Fprintf(&b, "\nBranch: %s", *s.Branch)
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
		fmt.Fprintf(&b, "\nDirectory: %s", *s.Cwd)
	}
	if up := s.Uptime(); up != "" {
		fmt.Fprintf(&b, "\nUptime: %s", up)
	}
	if s.IsCurrent {
		b.WriteString("\nCurrent repo: yes")
	}
	b.WriteString("\n\nEnter to open  ·  Actions: Kill / Force Kill / Copy URL")
	return b.String()
}

func appBaseTexts(app apps.App, title string) []string {
	texts := make([]string, 0, len(app.Names)+1)
	for _, name := range app.Names {
		if app.BundleID != "" && strings.EqualFold(strings.TrimSpace(name), strings.TrimSpace(app.BundleID)) {
			continue
		}
		texts = append(texts, name)
	}
	return append(texts, title)
}

// searchableTexts keeps bundle ids out of very short queries, where a fuzzy
// subsequence over an identifier matches unrelated apps.
func searchableTexts(base []string, bundleID, query string) []string {
	if bundleID == "" || len([]rune(strings.TrimSpace(query))) < 3 {
		return base
	}
	out := make([]string, 0, len(base)+1)
	out = append(out, base...)
	return append(out, bundleID)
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

func (m *Model) refreshClipboardView() tea.Cmd {
	m.reloadClipboard()
	if m.mode == ModeClipboard {
		m.rebuildCandidates()
		m.recomputeRanked()
	}
	return m.maybeRequestOGPreview()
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
		baseTexts := appBaseTexts(app, title)
		texts := searchableTexts(baseTexts, app.BundleID, q)
		key := "app:" + app.Path
		cand := Candidate{Key: key, Title: title, Texts: baseTexts, BundleID: app.BundleID}
		aliases := m.aliasesFor(cand)
		_, contextBoost := m.contextMatch(cand, aliases)
		u := m.usage[key]
		fc[i] = fuzzy.Candidate{
			Key: app.Path, Texts: texts, Aliases: aliases,
			AliasBoost: m.cfg.Ranking.AliasBoost, ContextBoost: contextBoost,
			Weight: 1, Order: i, Target: i,
			Pinned: m.favorites[key], Usage: u.Count, LastUsed: u.LastUsedAt,
		}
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

func (m *Model) pinSelected() tea.Cmd {
	cand, ok := m.selectedCandidate()
	if !ok {
		return nil
	}
	m.toggleFavorite(cand.Key)
	if m.query != "" || m.input.Value() != "" {
		m.query = ""
		m.input.SetValue("")
		m.rebuildCandidates()
	}
	m.recomputeRankedKeeping(cand.Key)
	return nil
}

func (m *Model) recomputeRankedKeeping(key string) {
	found := false
	for _, c := range m.results {
		if c.Key == key {
			found = true
			break
		}
	}
	if !found {
		return
	}
	m.recomputeRanked()
	for i, c := range m.results {
		if c.Key == key {
			m.selected = i
			return
		}
	}
}

func (m *Model) toggleFavorite(key string) {
	if key == "" {
		return
	}
	if m.favorites == nil {
		m.favorites = map[string]bool{}
	}
	pinned := !m.favorites[key]
	if m.store != nil {
		if err := m.store.SetFavorite(key, pinned, m.now()); err != nil {
			m.setStatusErr(err)
			return
		}
	}
	if pinned {
		m.favorites[key] = true
		m.setStatusInfo("Pinned to top")
	} else {
		delete(m.favorites, key)
		m.setStatusInfo("Unpinned")
	}
}

func filterActions(actions []Action, query string) []Action {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return actions
	}
	out := make([]Action, 0, len(actions))
	for _, a := range actions {
		if strings.Contains(strings.ToLower(a.Label), q) {
			out = append(out, a)
		}
	}
	return out
}

func (m *Model) filteredActions() []Action {
	return filterActions(m.actionCand.Actions, m.actionInput.Value())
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
		return "(empty text)"
	}
	runes := []rune(oneLine)
	if len(runes) > 80 {
		return string(runes[:80]) + "…"
	}
	return oneLine
}

func kindLabel(kind string) string {
	if kind == "image" {
		return "Image"
	}
	return "Text"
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
