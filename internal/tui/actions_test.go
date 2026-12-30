package tui

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/0froq/termcast/internal/apps"
	"github.com/0froq/termcast/internal/clipboard"
	"github.com/0froq/termcast/internal/config"
	"github.com/0froq/termcast/internal/executil"
	"github.com/0froq/termcast/internal/files"
	"github.com/0froq/termcast/internal/ooresolve"
	"github.com/0froq/termcast/internal/plugins"
	"github.com/0froq/termcast/internal/scripts"
	"github.com/0froq/termcast/internal/store"
	"github.com/trimwork/oo/rules"
)

func TestOpeningActionsKeepTermcastOpen(t *testing.T) {
	t.Setenv("TERM_PROGRAM", "ghostty")
	runner := executil.Func(func(ctx context.Context, name string, args ...string) ([]byte, error) {
		return nil, nil
	})
	m := &Model{
		runner: runner,
		nowFn:  time.Now,
		usage:  map[string]store.Usage{},
	}
	app := apps.App{Path: "/Applications/Demo.app"}
	file := files.File{Path: "/tmp/demo.txt"}
	ooPlan := ooresolve.Plan{
		Rule:    "port",
		Target:  rules.Target{Kind: rules.KindURL, URL: "https://example.com"},
		Handler: "browser",
		Display: "https://example.com",
	}
	cases := []struct {
		name string
		cmd  tea.Cmd
	}{
		{name: "app open", cmd: m.runAppOpen(app)},
		{name: "app reveal", cmd: m.runAppReveal(app)},
		{name: "url open", cmd: m.openURLCommand("https://example.com")},
		{name: "file open", cmd: m.runFileOpen(file)},
		{name: "file reveal", cmd: m.runFileReveal(file)},
		{name: "open file with", cmd: m.runOpenFileWith(file, app)},
		{name: "oo open", cmd: m.runOOOpen(ooPlan)},
	}
	for _, tc := range cases {
		msg := tc.cmd()
		done, ok := msg.(actionDoneMsg)
		if !ok {
			t.Errorf("%s message = %T, want actionDoneMsg", tc.name, msg)
			continue
		}
		if done.err != nil {
			t.Errorf("%s err = %v", tc.name, done.err)
		}
		if done.quit {
			t.Errorf("%s quit = true, want termcast to stay open", tc.name)
		}
		if !done.reset {
			t.Errorf("%s reset = false, want launcher input reset", tc.name)
		}
	}
}

func TestOpenActionHidesRexQuickTerminalConcurrently(t *testing.T) {
	t.Setenv("TERM_PROGRAM", "rex")
	var mu sync.Mutex
	hideDone := make(chan struct{})
	releaseHide := make(chan struct{})
	openedWhileHidePending := false
	hideTimedOut := false
	runner := executil.Func(func(ctx context.Context, name string, args ...string) ([]byte, error) {
		if name == "osascript" {
			defer close(hideDone)
			select {
			case <-releaseHide:
			case <-time.After(2 * time.Second):
				mu.Lock()
				hideTimedOut = true
				mu.Unlock()
			}
			return []byte("hidden\n"), nil
		}
		if name == "open" {
			mu.Lock()
			select {
			case <-hideDone:
			default:
				openedWhileHidePending = true
			}
			mu.Unlock()
			select {
			case <-releaseHide:
			default:
				close(releaseHide)
			}
		}
		return nil, nil
	})
	m := &Model{runner: runner}
	done, ok := m.runAppOpen(apps.App{Path: "/Applications/Demo.app"})().(actionDoneMsg)
	if !ok || done.err != nil {
		t.Fatalf("open message = %+v", done)
	}
	mu.Lock()
	defer mu.Unlock()
	if hideTimedOut {
		t.Fatal("hide blocked open")
	}
	if !openedWhileHidePending {
		t.Fatal("open waited for hide to finish, want them concurrent")
	}
}

func TestOpenRexHidesQuickTerminalBeforeShowingMainWindow(t *testing.T) {
	t.Setenv("TERM_PROGRAM", "rex")
	var mu sync.Mutex
	var events []string
	showStarted := make(chan struct{})
	overlap := false
	runner := executil.Func(func(ctx context.Context, name string, args ...string) ([]byte, error) {
		if name != "osascript" {
			return nil, nil
		}
		script := strings.Join(args, " ")
		if strings.Contains(script, "client.quick_terminal.toggle") {
			mu.Lock()
			events = append(events, "hide-start")
			mu.Unlock()
			select {
			case <-showStarted:
				mu.Lock()
				overlap = true
				mu.Unlock()
			case <-time.After(150 * time.Millisecond):
			}
			mu.Lock()
			events = append(events, "hide-end")
			mu.Unlock()
			return []byte("hidden\n"), nil
		}
		if strings.Contains(script, "show targetSession") {
			mu.Lock()
			events = append(events, "show")
			mu.Unlock()
			close(showStarted)
			return []byte("shown\n"), nil
		}
		return nil, nil
	})
	m := &Model{runner: runner}
	done, ok := m.runAppOpen(apps.App{Path: "/Applications/Rex.app", BundleID: "com.superlogical.rex"})().(actionDoneMsg)
	if !ok || done.err != nil {
		t.Fatalf("open message = %+v", done)
	}
	mu.Lock()
	defer mu.Unlock()
	if overlap {
		t.Fatal("show main window started while quick terminal hide was still running")
	}
	if got := strings.Join(events, ","); got != "hide-start,hide-end,show" {
		t.Fatalf("events = %q, want hide then show", got)
	}
}

func TestOpenActionResetClearsLauncherQuery(t *testing.T) {
	m := New(Options{Config: config.Default()})
	m.mode = ModeApps
	m.query = "lody"
	m.input.SetValue("lody")
	m.selected = 1
	m.Update(actionDoneMsg{reset: true})
	if m.mode != ModeRoot || m.query != "" || m.input.Value() != "" || m.selected != 0 {
		t.Fatalf("after reset mode=%v query=%q input=%q selected=%d", m.mode, m.query, m.input.Value(), m.selected)
	}
}

func TestCopyKeepsTermcastOpen(t *testing.T) {
	m := &Model{}
	if cmd := m.copyTextCmd("hello"); cmd != nil {
		t.Fatalf("copy command = %T, want nil so the launcher stays open", cmd)
	}
	if m.statusInfo != "Copied" {
		t.Fatalf("statusInfo = %q, want Copied", m.statusInfo)
	}
}

func TestSilentScriptKeepsTermcastOpen(t *testing.T) {
	m := &Model{}
	_, cmd := m.handleScriptDone(scriptDoneMsg{
		script: scripts.Script{Title: "Demo", Mode: "silent"},
		result: scripts.RunResult{},
	})
	if cmd != nil {
		t.Fatalf("silent script command = %T, want nil", cmd)
	}
	if m.statusInfo != "Demo" {
		t.Fatalf("statusInfo = %q, want Demo", m.statusInfo)
	}
}

func TestDefaultPluginResultKeepsTermcastOpen(t *testing.T) {
	m := &Model{}
	_, cmd := m.handlePluginInvoke(pluginInvokeMsg{
		pluginName: "Demo",
		result:     plugins.InvokeResult{OK: true, Message: "Done"},
	})
	if cmd != nil {
		t.Fatalf("plugin command = %T, want nil", cmd)
	}
	if m.statusInfo != "Done" {
		t.Fatalf("statusInfo = %q, want Done", m.statusInfo)
	}
}

type recordingPasteboard struct {
	written string
}

func (p *recordingPasteboard) Snapshot() (clipboard.Snapshot, error) {
	return clipboard.Snapshot{}, nil
}
func (p *recordingPasteboard) ReadText() (string, error) { return "", nil }
func (p *recordingPasteboard) ReadImagePNG() ([]byte, int, int, error) {
	return nil, 0, 0, clipboard.ErrNoImage
}
func (p *recordingPasteboard) WriteText(text string) error {
	p.written = text
	return nil
}

var _ clipboard.Pasteboard = (*recordingPasteboard)(nil)

func clipboardPickModel(t *testing.T, runner executil.Runner, pb clipboard.Pasteboard) *Model {
	t.Helper()
	m := &Model{runner: runner, pb: pb, nowFn: time.Now}
	m.clipItems = []store.ClipboardItem{{ID: 1, Kind: "text", Text: "hello"}}
	m.buildClipboardCandidates()
	if len(m.clipCands) != 1 || len(m.clipCands[0].Actions) < 2 {
		t.Fatalf("clipCands = %+v, want one candidate with actions", m.clipCands)
	}
	return m
}

func TestClipboardEnterPastesIntoFocusedInput(t *testing.T) {
	t.Setenv("TERM_PROGRAM", "rex")
	var calls []string
	runner := executil.Func(func(ctx context.Context, name string, args ...string) ([]byte, error) {
		script := strings.Join(args, " ")
		switch {
		case strings.Contains(script, "client.quick_terminal.toggle"):
			calls = append(calls, "hide")
			return []byte("hidden\n"), nil
		case strings.Contains(script, "keystroke \"v\""):
			calls = append(calls, "paste")
			return nil, nil
		}
		return nil, nil
	})
	pb := &recordingPasteboard{}
	m := clipboardPickModel(t, runner, pb)
	if got := m.clipCands[0].Actions[0].Label; got != "Paste" {
		t.Fatalf("first action = %q, want Paste", got)
	}
	cmd := m.clipCands[0].Actions[0].Run(m)
	if cmd == nil {
		t.Fatal("clipboard paste returned nil command")
	}
	msg := cmd()
	if pb.written != "hello" {
		t.Fatalf("clipboard written = %q, want hello", pb.written)
	}
	if got := strings.Join(calls, ","); got != "hide,paste" {
		t.Fatalf("calls = %q, want hide then paste", got)
	}
	done, ok := msg.(actionDoneMsg)
	if !ok || !done.reset || done.quit {
		t.Fatalf("clipboard paste message = %+v, want reset without quit", msg)
	}
}

func TestClipboardCopyHidesRexQuickTerminal(t *testing.T) {
	t.Setenv("TERM_PROGRAM", "rex")
	hidden := false
	runner := executil.Func(func(ctx context.Context, name string, args ...string) ([]byte, error) {
		if name == "osascript" && strings.Contains(strings.Join(args, " "), "client.quick_terminal.toggle") {
			hidden = true
			return []byte("hidden\n"), nil
		}
		return nil, nil
	})
	pb := &recordingPasteboard{}
	m := clipboardPickModel(t, runner, pb)
	copyAction := m.clipCands[0].Actions[1]
	if copyAction.Label != "Copy" {
		t.Fatalf("second action = %q, want Copy", copyAction.Label)
	}
	cmd := copyAction.Run(m)
	if cmd == nil {
		t.Fatal("clipboard copy returned nil command, want quick terminal hide")
	}
	msg := cmd()
	if !hidden {
		t.Fatal("quick terminal hide was not called")
	}
	if pb.written != "hello" {
		t.Fatalf("clipboard written = %q, want hello", pb.written)
	}
	done, ok := msg.(actionDoneMsg)
	if !ok || done.reset != true || done.quit {
		t.Fatalf("clipboard copy message = %+v, want reset without quit", msg)
	}
}
