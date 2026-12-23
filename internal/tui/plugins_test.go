package tui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/0froq/termcast/internal/config"
	"github.com/0froq/termcast/internal/plugins"
	"github.com/0froq/termcast/internal/store"
)

func demoManifest() plugins.Manifest {
	return plugins.Manifest{
		ID: "demo", Name: "Demo", Mode: plugins.ModeBoth, Prefix: "demo",
		Enabled: true, TimeoutMS: 3000,
	}
}

func TestPluginCandidatesConvertItemsAndActions(t *testing.T) {
	pm := demoManifest()
	m := &Model{}
	items := []plugins.Item{
		{
			ID: "hello", Title: "Say Hello", Subtitle: "Greeting",
			Searchable: []string{"hi", "demo"},
			Preview:    "Preview text",
			Image:      "/tmp/demo.png",
			Actions: []plugins.Action{
				{ID: "open", Label: "Open"},
				{ID: "greet", Label: "Greet", Destructive: true, Confirm: "Sure?", Params: []plugins.Param{
					{Name: "name", Label: "Name", Default: "World"},
					{Name: "punct", Placeholder: "Punctuation", Default: "!"},
				}},
			},
		},
		{ID: "badimg", Title: "Bad Image", Image: "/tmp/demo.webp"},
	}
	cands := m.pluginCandidates(pm, items)
	if len(cands) != 2 {
		t.Fatalf("candidates = %+v, want 2", cands)
	}
	c := cands[0]
	if c.Key != "plugin:demo:hello" || c.PluginID != "demo" || c.PluginItemID != "hello" {
		t.Errorf("candidate identity = %+v", c)
	}
	if c.ImagePath != "/tmp/demo.png" || c.Preview != "Preview text" {
		t.Errorf("preview fields = %+v", c)
	}
	for _, want := range []string{"Say Hello", "Greeting", "hi", "demo"} {
		found := false
		for _, text := range c.Texts {
			if text == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("texts = %v, missing %q", c.Texts, want)
		}
	}
	if len(c.Actions) != 2 || c.Actions[0].Label != "Open" || c.Actions[1].Label != "Greet" {
		t.Fatalf("actions = %+v", c.Actions)
	}
	if !c.Actions[1].Destructive || c.Actions[1].Confirm != "Sure?" {
		t.Errorf("destructive action flags = %+v", c.Actions[1])
	}
	if cands[1].ImagePath != "" {
		t.Errorf("unsupported image extension kept: %q", cands[1].ImagePath)
	}
	if got := candidateTag(c.Key); got != "PLUG" {
		t.Errorf("candidateTag = %q, want PLUG", got)
	}
}

func TestPluginActionPromptUsesOrderedParamsAndDefaults(t *testing.T) {
	pm := demoManifest()
	m := &Model{}
	cands := m.pluginCandidates(pm, []plugins.Item{{
		ID: "hello", Title: "Say Hello",
		Actions: []plugins.Action{{
			ID: "greet", Label: "Greet",
			Params: []plugins.Param{
				{Name: "name", Label: "Name", Default: "World"},
				{Name: "punct", Placeholder: "Punctuation", Default: "!"},
			},
		}},
	}})
	if len(cands) != 1 || len(cands[0].Actions) != 1 {
		t.Fatalf("candidates = %+v", cands)
	}
	cmd := cands[0].Actions[0].Run(m)
	if cmd == nil || m.prompt == nil {
		t.Fatal("plugin action with params did not open a prompt")
	}
	p := m.prompt
	if p.Kind != "plugin" || p.PluginID != "demo" || p.PluginItemID != "hello" || p.PluginActionID != "greet" {
		t.Errorf("prompt state = %+v", p)
	}
	if strings.Join(p.PluginParamNames, ",") != "name,punct" {
		t.Errorf("param names = %v, want ordered [name punct]", p.PluginParamNames)
	}
	if strings.Join(p.Labels, ",") != "Name,Punctuation" {
		t.Errorf("labels = %v, want [Name Punctuation]", p.Labels)
	}
	if strings.Join(p.Defaults, ",") != "World,!" || p.Input.Value() != "World" {
		t.Errorf("defaults = %v, input = %q", p.Defaults, p.Input.Value())
	}
}

func TestPluginPrefixMatchingAndConflict(t *testing.T) {
	dir := t.TempDir()
	writeManifest(t, dir, "demo.toml", "name = \"Demo\"\ncommand = \"sh\"\nmode = \"both\"\nprefix = \"demo\"\n")
	writeManifest(t, dir, "clash.toml", "name = \"Clash\"\ncommand = \"sh\"\nprefix = \"clip\"\n")
	cfg := config.Default()
	cfg.Plugins.Dirs = []string{dir}
	m := &Model{cfg: cfg, cwd: "/work"}
	m.loadPlugins()
	defer m.Close()
	if m.statusErr == "" || !strings.Contains(m.statusErr, "conflicts with clipboard") {
		t.Errorf("statusErr = %q, want prefix conflict", m.statusErr)
	}
	id, rest, ok := m.matchPluginPrefix("DEMO hello world")
	if !ok || id != "demo" || rest != "hello world" {
		t.Fatalf("matchPluginPrefix = %q, %q, %v; want demo, hello world, true", id, rest, ok)
	}
	if _, _, ok := m.matchPluginPrefix("demo"); ok {
		t.Error("prefix without trailing space must not match")
	}
	if _, _, ok := m.matchPluginPrefix("clip thing"); ok {
		t.Error("conflicting plugin prefix must not be registered")
	}
	prefixCands := m.pluginPrefixCandidates()
	if len(prefixCands) != 1 || prefixCands[0].Key != "prefix:demo" || prefixCands[0].Subtitle != "Demo" {
		t.Fatalf("pluginPrefixCandidates = %+v", prefixCands)
	}
	if got := m.switchPluginView("demo", "hello"); got == nil {
		t.Error("switchPluginView returned nil cmd")
	}
	if m.mode != ModePlugin || m.pluginViewID != "demo" || m.query != "hello" {
		t.Errorf("view state = mode %v plugin %q query %q", m.mode, m.pluginViewID, m.query)
	}
	if got := m.activePrefix(); got != "demo" {
		t.Errorf("activePrefix = %q, want demo", got)
	}
	if got := m.placeholderFor(ModePlugin); !strings.Contains(got, "Demo") {
		t.Errorf("placeholder = %q", got)
	}
}

func TestHandlePluginQueryIsolatesPluginErrors(t *testing.T) {
	good := demoManifest()
	bad := plugins.Manifest{ID: "bad", Name: "Bad", Mode: plugins.ModeRoot, Enabled: true, TimeoutMS: 3000}
	m := &Model{
		cfg:             config.Default(),
		nowFn:           time.Now,
		usage:           map[string]store.Usage{},
		pluginManifests: []plugins.Manifest{good, bad},
		pluginByID:      map[string]plugins.Manifest{good.ID: good, bad.ID: bad},
		pluginCands:     map[string][]Candidate{},
		pluginErrByID:   map[string]string{},
		pluginLoading:   true,
		mode:            ModeRoot,
		query:           "Alpha",
	}
	_, cmd := m.handlePluginQuery(pluginQueryMsg{
		seq: m.pluginSeq, query: "Alpha", mode: ModeRoot,
		results: map[string][]plugins.Item{good.ID: {{ID: "a", Title: "Alpha"}}},
		errs:    map[string]error{bad.ID: errors.New("boom")},
	})
	if cmd != nil {
		t.Error("preview command should be nil without a manager")
	}
	if m.pluginLoading {
		t.Error("pluginLoading still true after response")
	}
	if got := m.pluginErrByID[bad.ID]; got != "boom" {
		t.Errorf("plugin error = %q, want boom", got)
	}
	if !strings.Contains(m.statusErr, "Plugin Bad: boom") {
		t.Errorf("statusErr = %q", m.statusErr)
	}
	if len(m.pluginCands[good.ID]) != 1 || m.pluginCands[bad.ID] != nil {
		t.Errorf("plugin candidates = %+v", m.pluginCands)
	}
	found := false
	for _, cand := range m.results {
		if cand.Key == "plugin:demo:a" {
			found = true
		}
	}
	if !found {
		t.Errorf("results = %+v, missing plugin candidate", m.results)
	}

	// A late canceled response must not alter state.
	m.pluginCands[good.ID] = nil
	m.mode = ModePlugin
	m.pluginViewID = good.ID
	m.mode = ModeRoot
	_, _ = m.handlePluginQuery(pluginQueryMsg{
		seq: m.pluginSeq - 1, query: "Alpha", mode: ModeRoot,
		errs: map[string]error{bad.ID: errors.New("stale")},
	})
	if m.pluginErrByID[bad.ID] != "boom" {
		t.Errorf("stale response changed error to %q", m.pluginErrByID[bad.ID])
	}
}

func TestHandlePluginInvokeShowsErrorsAndOutput(t *testing.T) {
	m := &Model{width: 100, height: 30}
	_, _ = m.handlePluginInvoke(pluginInvokeMsg{
		pluginName: "Demo",
		result:     plugins.InvokeResult{OK: false, Error: "boom"},
	})
	if !strings.Contains(m.statusErr, "Demo: boom") {
		t.Fatalf("statusErr = %q", m.statusErr)
	}
	_, _ = m.handlePluginInvoke(pluginInvokeMsg{
		pluginName: "Demo",
		result:     plugins.InvokeResult{OK: true, Display: "status", Message: "Saved"},
	})
	if m.statusInfo != "Saved" || m.statusErr != "" {
		t.Fatalf("statusInfo = %q statusErr = %q", m.statusInfo, m.statusErr)
	}
	_, _ = m.handlePluginInvoke(pluginInvokeMsg{
		pluginName: "Demo", actionLabel: "Greet",
		result: plugins.InvokeResult{OK: true, Display: "inline", Output: "Hello\n"},
	})
	if m.output == nil || m.output.Kind != "inline" || m.output.Title != "Greet" || m.output.Copy != "Hello" {
		t.Fatalf("output = %+v", m.output)
	}
}

func writeManifest(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
