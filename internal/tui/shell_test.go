package tui

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/cvt"

	"github.com/0froq/termcast/internal/config"
)

func newTestShellModel(t *testing.T) *Model {
	t.Helper()
	if _, err := os.Stat("/bin/sh"); err != nil {
		t.Skip("/bin/sh unavailable")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	m := New(Options{Config: config.Default(), Shell: "/bin/sh", Cwd: home})
	m.width, m.height = 80, 24
	t.Cleanup(m.Close)
	return m
}

func TestDefaultShellPrefixEntersShellMode(t *testing.T) {
	m := New(Options{})
	cases := []struct {
		value     string
		wantMode  Mode
		wantQuery string
		wantOK    bool
	}{
		{">", ModeRoot, "", false},
		{"> ", ModeShell, "", true},
		{"> ls -la", ModeShell, "ls -la", true},
		{" ", ModeRoot, "", false},
		{"ls -la", ModeRoot, "", false},
		{"app foo", ModeApps, "foo", true},
	}
	for _, tc := range cases {
		mode, query, ok := m.matchPrefix(tc.value)
		if mode != tc.wantMode || query != tc.wantQuery || ok != tc.wantOK {
			t.Errorf("matchPrefix(%q) = (%v, %q, %v), want (%v, %q, %v)", tc.value, mode, query, ok, tc.wantMode, tc.wantQuery, tc.wantOK)
		}
	}
}

func TestSingleSpaceShellPrefix(t *testing.T) {
	cfg := config.Default()
	cfg.Prefixes.Shell = " "
	m := New(Options{Config: cfg})
	cases := []struct {
		value     string
		wantMode  Mode
		wantQuery string
		wantOK    bool
	}{
		{" ", ModeShell, "", true},
		{" ls -la", ModeShell, "ls -la", true},
		{"> ", ModeRoot, "", false},
		{"app foo", ModeApps, "foo", true},
	}
	for _, tc := range cases {
		mode, query, ok := m.matchPrefix(tc.value)
		if mode != tc.wantMode || query != tc.wantQuery || ok != tc.wantOK {
			t.Errorf("matchPrefix(%q) = (%v, %q, %v), want (%v, %q, %v)", tc.value, mode, query, ok, tc.wantMode, tc.wantQuery, tc.wantOK)
		}
	}
}

func TestLeadingSpaceStartsPersistentShellSession(t *testing.T) {
	m := newTestShellModel(t)
	m.cfg.Prefixes.Shell = " "
	m.input.SetValue(" ")
	cmd := m.onInputChanged()
	if m.mode != ModeShell {
		t.Fatalf("mode = %v, want ModeShell", m.mode)
	}
	if m.shellSession == nil {
		t.Fatal("shellSession = nil, want a persistent shell session")
	}
	if cmd == nil {
		t.Fatal("expected a shell output read command")
	}
	session := m.shellSession
	if session.cols != 76 || session.rows != 19 {
		t.Fatalf("session size = %dx%d, want 76x19 (terminal minus input box, frame, padding and status bar)", session.cols, session.rows)
	}
	if !session.atShellPrompt() {
		t.Fatal("new interactive shell should own the foreground process group")
	}

	// Ctrl+] returns to termcast while keeping the shell session alive.
	_, _ = m.Update(tea.KeyPressMsg{Code: ']', Mod: tea.ModCtrl})
	if m.mode != ModeRoot {
		t.Fatalf("mode after Ctrl+] = %v, want ModeRoot", m.mode)
	}
	if m.shellSession != session {
		t.Fatal("Ctrl+] should keep the shell session alive")
	}

	// A leading space resumes the same session.
	m.input.SetValue(" ")
	m.onInputChanged()
	if m.mode != ModeShell || m.shellSession != session {
		t.Fatalf("re-entering shell = mode %v session %p, want ModeShell and same session", m.mode, m.shellSession)
	}

	// Esc at the shell prompt leaves shell mode without closing the session.
	_, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.mode != ModeRoot {
		t.Fatalf("mode after Esc = %v, want ModeRoot", m.mode)
	}
	if m.shellSession != session {
		t.Fatal("Esc at the shell prompt should keep the session alive")
	}
}

func TestBackspaceStaysInShell(t *testing.T) {
	m := newTestShellModel(t)
	m.input.SetValue("> ")
	m.onInputChanged()
	m.Update(tea.KeyPressMsg{Code: 'e', Text: "e"})
	m.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	m.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	if m.mode != ModeShell {
		t.Fatal("backspace should stay in shell, even at an empty prompt")
	}
}

func TestFocusLossResetsIdleShell(t *testing.T) {
	m := newTestShellModel(t)
	m.input.SetValue("> ")
	m.onInputChanged()
	session := m.shellSession
	_, _ = m.Update(tea.FocusMsg{})
	if m.mode != ModeRoot || m.shellSession != session {
		t.Fatalf("focus on idle shell = mode %v, want root with session kept", m.mode)
	}
	m.input.SetValue("> ")
	m.onInputChanged()
	_, _ = m.Update(tea.BlurMsg{})
	if m.mode != ModeRoot || m.shellSession != session {
		t.Fatalf("blur on idle shell = mode %v, want root with session kept", m.mode)
	}
}

func TestShellExitReturnsToRoot(t *testing.T) {
	m := newTestShellModel(t)
	m.input.SetValue("> ")
	m.onInputChanged()
	session := m.shellSession
	if session == nil {
		t.Fatal("shellSession = nil")
	}
	session.Close()
	_, _ = m.Update(shellExitMsg{session: session})
	if m.mode != ModeRoot {
		t.Fatalf("mode after exit = %v, want ModeRoot", m.mode)
	}
	if m.shellSession != nil {
		t.Fatal("shellSession should be cleared after exit")
	}
	if !strings.Contains(m.statusInfo, "Shell exited") {
		t.Fatalf("statusInfo = %q, want shell exited", m.statusInfo)
	}
}

func TestShellArgsUseLoginInteractiveConfig(t *testing.T) {
	for _, shell := range []string{"/bin/zsh", "/bin/bash", "/opt/homebrew/bin/fish"} {
		if got := shellArgs(shell); !reflect.DeepEqual(got, []string{"-il"}) {
			t.Errorf("shellArgs(%q) = %q, want [-il]", shell, got)
		}
	}
}

func TestShellPathDefaultsFromEnv(t *testing.T) {
	t.Setenv("SHELL", "/bin/bash")
	m := New(Options{})
	if got := m.shellPath(); got != "/bin/bash" {
		t.Fatalf("shellPath = %q, want /bin/bash", got)
	}
}

func TestShellScrollbackRendersHistory(t *testing.T) {
	emu := cvt.NewSafeEmulator(20, 3)
	emu.SetScrollbackSize(100)
	for i := 0; i < 5; i++ {
		_, _ = emu.WriteString(fmt.Sprintf("line%d\r\n", i))
	}
	out := renderShellScrollback(emu, 20, 3, 2)
	for _, want := range []string{"line1", "line2", "line3"} {
		if !strings.Contains(out, want) {
			t.Errorf("scrollback view missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "line4") {
		t.Errorf("scrollback view should not show the bottom line while scrolled:\n%s", out)
	}
}

func TestQuitKeyAndEscExitBehavior(t *testing.T) {
	cfg := config.Default()
	cfg.Keys.Quit = "ctrl+x"
	m := New(Options{Config: cfg})
	if got := m.quitKey(); got != "ctrl+x" {
		t.Fatalf("quitKey = %q, want configured ctrl+x", got)
	}

	// Esc at the root is no longer an exit binding.
	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if cmd != nil {
		t.Fatal("Esc at root should not exit termcast")
	}

	_, cmd = m.Update(tea.KeyPressMsg{Code: 'x', Mod: tea.ModCtrl})
	if cmd == nil {
		t.Fatal("configured quit key should return a quit command")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("quit key command = %T, want tea.QuitMsg", cmd())
	}
}
