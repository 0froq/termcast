package tui

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/0froq/termcast/internal/config"
)

func TestShellPrefixEntersShellMode(t *testing.T) {
	m := New(Options{})
	cases := []struct {
		value     string
		wantMode  Mode
		wantQuery string
		wantOK    bool
	}{
		{"$", ModeShell, "", true},
		{"$ls -la", ModeShell, "ls -la", true},
		{"$ ls -la", ModeShell, "ls -la", true},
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

func TestTypingDollarSwitchesToShellMode(t *testing.T) {
	m := New(Options{Shell: "/bin/zsh"})
	m.mode = ModeRoot
	m.input.SetValue("$")
	m.onInputChanged()
	if m.mode != ModeShell {
		t.Fatalf("mode = %v, want ModeShell", m.mode)
	}
	if got := m.activePrefix(); got != "$" {
		t.Fatalf("activePrefix = %q, want $", got)
	}
	if got := m.input.Value(); got != "" {
		t.Fatalf("input value = %q, want empty command prompt", got)
	}
	if !strings.Contains(m.placeholderFor(ModeShell), "shell command") {
		t.Fatalf("placeholder = %q, want shell command hint", m.placeholderFor(ModeShell))
	}
}

func TestShellCandidatesShowCommandAndRuntime(t *testing.T) {
	m := New(Options{Config: config.Default(), Shell: "/bin/zsh", Cwd: "/tmp/project"})
	m.mode = ModeShell
	m.query = "git status"
	m.input.SetValue("git status")
	m.rebuildCandidates()
	m.recomputeRanked()
	if len(m.results) != 1 {
		t.Fatalf("results = %+v, want one shell candidate", m.results)
	}
	got := m.results[0]
	if got.Title != "git status" || !strings.Contains(got.Subtitle, "Shell command") {
		t.Fatalf("candidate = %+v", got)
	}
	for _, want := range []string{"/bin/zsh", "-ilc", "/tmp/project", "returns here"} {
		if !strings.Contains(got.Preview, want) {
			t.Errorf("preview missing %q:\n%s", want, got.Preview)
		}
	}
	if len(got.Actions) == 0 || got.Actions[0].Label != "Run" {
		t.Fatalf("actions = %+v, want Run", got.Actions)
	}
}

func TestShellArgsUseLoginInteractiveConfig(t *testing.T) {
	zsh := shellArgs("/bin/zsh", "echo hi")
	if len(zsh) != 2 || zsh[0] != "-ilc" || zsh[1] != "echo hi" {
		t.Errorf("zsh args = %q", zsh)
	}
	fish := shellArgs("/opt/homebrew/bin/fish", "echo hi")
	if len(fish) != 2 || fish[0] != "-lic" || fish[1] != "echo hi" {
		t.Errorf("fish args = %q", fish)
	}
}

func TestShellExecCmdUsesCwdAndConfiguredShell(t *testing.T) {
	m := New(Options{Config: config.Default(), Shell: "/bin/zsh", Cwd: "/tmp/project"})
	cmd := m.shellExecCmd("echo hi")
	if cmd.Dir != "/tmp/project" {
		t.Errorf("Dir = %q, want /tmp/project", cmd.Dir)
	}
	wantArgs := []string{"/bin/zsh", "-ilc", "echo hi"}
	if len(cmd.Args) != len(wantArgs) {
		t.Fatalf("Args = %q, want %q", cmd.Args, wantArgs)
	}
	for i := range wantArgs {
		if i == 0 {
			if cmd.Args[0] != "/bin/zsh" && !strings.HasSuffix(cmd.Args[0], "/zsh") {
				t.Errorf("Args[0] = %q, want zsh", cmd.Args[0])
			}
			continue
		}
		if cmd.Args[i] != wantArgs[i] {
			t.Errorf("Args[%d] = %q, want %q", i, cmd.Args[i], wantArgs[i])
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

func TestShellDoneClearsPromptAndReportsStatus(t *testing.T) {
	m := New(Options{Shell: "/bin/zsh"})
	m.mode = ModeShell
	m.input.SetValue("ls")
	m.query = "ls"
	m.rebuildCandidates()
	m.recomputeRanked()

	_, _ = m.Update(shellDoneMsg{command: "ls"})
	if m.mode != ModeShell {
		t.Fatalf("mode = %v, want ModeShell to stay resident", m.mode)
	}
	if got := m.input.Value(); got != "" {
		t.Fatalf("input = %q, want cleared after completion", got)
	}
	if !strings.Contains(m.statusInfo, "$ ls") {
		t.Fatalf("statusInfo = %q, want command", m.statusInfo)
	}

	fail := exec.Command("/bin/sh", "-c", "exit 3")
	err := fail.Run()
	if err == nil {
		t.Fatal("expected exit error from helper command")
	}
	m.input.SetValue("false")
	m.query = "false"
	_, _ = m.Update(shellDoneMsg{command: "false", err: err})
	if !strings.Contains(m.statusErr, "exit code 3") || !strings.Contains(m.statusErr, "false") {
		t.Fatalf("statusErr = %q, want exit code and command", m.statusErr)
	}
	if got := m.input.Value(); got != "" {
		t.Fatalf("input = %q, want cleared after failure", got)
	}
}

func TestRunShellCommandRejectsEmptyCommand(t *testing.T) {
	m := New(Options{Shell: "/bin/zsh"})
	if cmd := m.runShellCommand("   "); cmd != nil {
		t.Fatal("runShellCommand(empty) should return nil")
	}
	if cmd := m.runShellCommand("echo hi"); cmd == nil {
		t.Fatal("runShellCommand should return a command")
	}
}
