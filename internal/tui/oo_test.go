package tui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/0froq/termcast/internal/config"
	"github.com/0froq/termcast/internal/executil"
	"github.com/trimwork/oo/rules"
)

func newOOTestModel(t *testing.T, cwd, configPath string, runner executil.Runner) *Model {
	t.Helper()
	t.Setenv("TERM_PROGRAM", "ghostty")
	t.Setenv("OO_CONFIG", configPath)
	m := New(Options{
		Config: config.Default(),
		Cwd:    cwd,
		Runner: runner,
		Now:    time.Now,
	})
	return m
}

func resolveOOQuery(t *testing.T, m *Model, query string) Candidate {
	t.Helper()
	m.input.SetValue(query)
	_ = m.onInputChanged()
	_, cmd := m.Update(ooDebounceMsg{seq: m.ooSeq, query: m.query})
	if cmd == nil {
		t.Fatal("oo debounce returned nil command")
	}
	_, _ = m.Update(cmd())
	for _, c := range m.results {
		if c.Key == "oo" || strings.HasPrefix(c.Key, "oo:") {
			return c
		}
	}
	t.Fatalf("results missing oo candidate for %q: %+v", query, resultTitles(m.results))
	return Candidate{}
}

func TestRootResolvesOOArgumentWithoutOOCommand(t *testing.T) {
	var calls []string
	runner := executil.Func(func(ctx context.Context, name string, args ...string) ([]byte, error) {
		calls = append(calls, strings.Join(append([]string{name}, args...), " "))
		return nil, nil
	})
	m := newOOTestModel(t, t.TempDir(), filepath.Join(t.TempDir(), "missing.toml"), runner)
	cand := resolveOOQuery(t, m, ":3000")
	if cand.Title != "http://localhost:3000" {
		t.Fatalf("candidate title = %q, want localhost URL", cand.Title)
	}
	if !strings.Contains(cand.Subtitle, "port") || !strings.Contains(cand.Preview, "Handler: browser") {
		t.Fatalf("candidate = %+v", cand)
	}
	msg := cand.Actions[0].Run(m)()
	done, ok := msg.(actionDoneMsg)
	if !ok || done.err != nil {
		t.Fatalf("open message = %+v", msg)
	}
	if len(calls) != 1 || calls[0] != "open http://localhost:3000" {
		t.Fatalf("runner calls = %v, want only system open", calls)
	}
}

type fakeOOlocal struct {
	target  string
	servers []rules.LocalServer
}

func (f *fakeOOlocal) Find(target string) ([]rules.LocalServer, error) {
	f.target = target
	return f.servers, nil
}

func TestRootOOArgumentResolvesLocalhostServers(t *testing.T) {
	var calls []string
	runner := executil.Func(func(ctx context.Context, name string, args ...string) ([]byte, error) {
		calls = append(calls, strings.Join(append([]string{name}, args...), " "))
		return nil, nil
	})
	m := newOOTestModel(t, t.TempDir(), filepath.Join(t.TempDir(), "missing.toml"), runner)
	finder := &fakeOOlocal{servers: []rules.LocalServer{{URL: "http://localhost:3000", Label: "http://localhost:3000  ghfs"}}}
	m.ooResolver.Local = finder
	cand := resolveOOQuery(t, m, ":ghfs")
	if cand.Title != "http://localhost:3000" || finder.target != "ghfs" {
		t.Fatalf("candidate = %+v, finder target = %q", cand, finder.target)
	}
	msg := cand.Actions[0].Run(m)()
	if done, ok := msg.(actionDoneMsg); !ok || done.err != nil {
		t.Fatalf("open message = %+v", msg)
	}
	if len(calls) != 1 || calls[0] != "open http://localhost:3000" {
		t.Fatalf("runner calls = %v", calls)
	}

	finder.servers = append(finder.servers, rules.LocalServer{URL: "http://localhost:5173", Label: "http://localhost:5173  ghfs"})
	resolveOOQuery(t, m, ":0froq/ghfs")
	var titles []string
	for _, c := range m.results {
		if strings.HasPrefix(c.Key, "oo:") {
			titles = append(titles, c.Title)
		}
	}
	if len(titles) != 2 || titles[0] != "http://localhost:3000" || titles[1] != "http://localhost:5173" {
		t.Fatalf("multiple local results = %v", titles)
	}
}

func TestRootOOCommandRuleConfirmsBeforeRunning(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "oo.toml")
	if err := os.WriteFile(configPath, []byte(`
[[rule]]
name = "standup"
match = '^standup$'
cmd = ["echo", "hi"]
`), 0o644); err != nil {
		t.Fatal(err)
	}
	var calls []string
	runner := executil.Func(func(ctx context.Context, name string, args ...string) ([]byte, error) {
		calls = append(calls, strings.Join(append([]string{name}, args...), " "))
		return nil, nil
	})
	m := newOOTestModel(t, dir, configPath, runner)
	cand := resolveOOQuery(t, m, "standup")
	action := cand.Actions[0]
	if !action.Destructive || action.Label != "Run" {
		t.Fatalf("action = %+v, want destructive Run", action)
	}
	if cmd := m.executeAction(cand.Key, action); cmd != nil || m.confirm == nil {
		t.Fatalf("executeAction cmd=%v confirm=%+v, want confirmation prompt", cmd, m.confirm)
	}
	if len(calls) != 0 {
		t.Fatalf("runner ran before confirmation: %v", calls)
	}
	_, openCmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if openCmd == nil {
		t.Fatal("confirm Enter returned nil command")
	}
	msg := openCmd()
	if done, ok := msg.(actionDoneMsg); !ok || done.err != nil {
		t.Fatalf("open message = %+v", msg)
	}
	if len(calls) != 1 || calls[0] != "echo hi" {
		t.Fatalf("runner calls = %v, want command rule only", calls)
	}
}
