package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0froq/termcast/internal/launchd"
	"github.com/0froq/termcast/internal/shell"
	"github.com/0froq/termcast/internal/update"
)

func TestParseArgs(t *testing.T) {
	cases := []struct {
		args    []string
		kind    commandKind
		cwd     string
		config  string
		inline  bool
		wantErr string
	}{
		{args: nil, kind: cmdTUI},
		{args: []string{"--inline"}, kind: cmdTUI, inline: true},
		{args: []string{"--inline", "--cwd", "/x"}, kind: cmdTUI, cwd: "/x", inline: true},
		{args: []string{"--cwd", "/x"}, kind: cmdTUI, cwd: "/x"},
		{args: []string{"--cwd=/y"}, kind: cmdTUI, cwd: "/y"},
		{args: []string{"--config", "/c.toml"}, kind: cmdTUI, config: "/c.toml"},
		{args: []string{"--config=/d.toml", "--cwd=/z"}, kind: cmdTUI, config: "/d.toml", cwd: "/z"},
		{args: []string{"daemon"}, kind: cmdDaemon},
		{args: []string{"daemon", "install"}, kind: cmdDaemonInstall},
		{args: []string{"daemon", "uninstall"}, kind: cmdDaemonUninstall},
		{args: []string{"daemon", "status"}, kind: cmdDaemonStatus},
		{args: []string{"doctor"}, kind: cmdDoctor},
		{args: []string{"update"}, kind: cmdUpdate},
		{args: []string{"shell", "install"}, kind: cmdShellInstall},
		{args: []string{"shell", "uninstall"}, kind: cmdShellUninstall},
		{args: []string{"shell", "status"}, kind: cmdShellStatus},
		{args: []string{"help"}, kind: cmdHelp},
		{args: []string{"--help"}, kind: cmdHelp},
		{args: []string{"version"}, kind: cmdVersion},
		{args: []string{"--version"}, kind: cmdVersion},
		{args: []string{"--bogus"}, wantErr: "unknown flag"},
		{args: []string{"doctor", "extra"}, wantErr: "unexpected argument"},
		{args: []string{"update", "extra"}, wantErr: "unexpected argument"},
		{args: []string{"--cwd"}, wantErr: "--cwd requires"},
		{args: []string{"--config"}, wantErr: "--config requires"},
		{args: []string{"extra"}, wantErr: "unexpected argument"},
		{args: []string{"daemon", "wat"}, wantErr: "unknown daemon command"},
		{args: []string{"daemon", "install", "extra"}, wantErr: "unexpected argument"},
		{args: []string{"shell"}, wantErr: "shell requires install, uninstall or status"},
		{args: []string{"shell", "wat"}, wantErr: "unknown shell command"},
		{args: []string{"shell", "install", "extra"}, wantErr: "unexpected argument"},
		{args: []string{"shell", "install", "--inline"}, wantErr: "--inline requires the TUI"},
	}
	for _, tc := range cases {
		got, err := parseArgs(tc.args)
		if tc.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("parseArgs(%v) err = %v, want %q", tc.args, err, tc.wantErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("parseArgs(%v) err = %v", tc.args, err)
			continue
		}
		if got.kind != tc.kind || got.cwd != tc.cwd || got.configPath != tc.config || got.inline != tc.inline {
			t.Errorf("parseArgs(%v) = %+v, want kind=%v cwd=%q config=%q inline=%v", tc.args, got, tc.kind, tc.cwd, tc.config, tc.inline)
		}
	}
}

func TestRunHelpVersionAndErrors(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := Run([]string{"-h"}, Options{Stdout: &out, Stderr: &errBuf}); code != 0 {
		t.Fatalf("help exit = %d", code)
	}
	for _, want := range []string{"Usage:", "termcast daemon install", "--cwd <path>", "termcast doctor", "termcast shell install", "termcast update", "--inline"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("help output missing %q:\n%s", want, out.String())
		}
	}

	out.Reset()
	errBuf.Reset()
	if code := Run([]string{"--version"}, Options{Stdout: &out, Stderr: &errBuf}); code != 0 || out.String() != "termcast "+Version+"\n" {
		t.Errorf("version = code %d output %q", code, out.String())
	}

	out.Reset()
	errBuf.Reset()
	if code := Run([]string{"--bogus"}, Options{Stdout: &out, Stderr: &errBuf}); code != 1 {
		t.Errorf("unknown flag exit = %d, want 1", code)
	}
	if !strings.Contains(errBuf.String(), "unknown flag") || !strings.Contains(errBuf.String(), "Usage:") {
		t.Errorf("unknown flag stderr = %q", errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	if code := Run([]string{"daemon", "wat"}, Options{Stdout: &out, Stderr: &errBuf}); code != 1 || !strings.Contains(errBuf.String(), "unknown daemon command") {
		t.Errorf("bad daemon subcommand = code %d stderr %q", code, errBuf.String())
	}
}

func TestRunUpdateCommand(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := Run([]string{"update"}, Options{
		Stdout: &out,
		Stderr: &errBuf,
		Update: func(ctx context.Context) (update.Result, error) {
			return update.Result{CurrentVersion: "0.1.0", LatestVersion: "0.2.0", Updated: true, Path: "/tmp/termcast"}, nil
		},
	})
	if code != 0 || errBuf.Len() != 0 {
		t.Fatalf("update = code %d stderr %q", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "updated termcast 0.1.0 -> 0.2.0") || !strings.Contains(out.String(), "/tmp/termcast") {
		t.Errorf("update stdout = %q", out.String())
	}

	out.Reset()
	errBuf.Reset()
	code = Run([]string{"update"}, Options{
		Stdout: &out,
		Stderr: &errBuf,
		Update: func(ctx context.Context) (update.Result, error) {
			return update.Result{CurrentVersion: "0.1.0", LatestVersion: "0.1.0"}, nil
		},
	})
	if code != 0 || !strings.Contains(out.String(), "up to date") {
		t.Errorf("up-to-date = code %d stdout %q stderr %q", code, out.String(), errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	code = Run([]string{"update"}, Options{
		Stdout: &out,
		Stderr: &errBuf,
		Update: func(ctx context.Context) (update.Result, error) {
			return update.Result{}, errors.New("network down")
		},
	})
	if code != 1 || !strings.Contains(errBuf.String(), "update: network down") {
		t.Errorf("update error = code %d stderr %q", code, errBuf.String())
	}
}

func TestRunTUIConfigError(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(bad, []byte("[currency\nprimary = \"USD\""), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	code := runTUI(parsed{configPath: bad}, &out, &errBuf, Options{})
	if code != 1 || !strings.Contains(errBuf.String(), "config") {
		t.Errorf("runTUI bad config = code %d stderr %q", code, errBuf.String())
	}
}

type fakeRunner struct {
	loaded bool
	calls  []string
}

func (f *fakeRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	f.calls = append(f.calls, name+" "+strings.Join(args, " "))
	if len(args) > 0 && args[0] == "print" {
		if f.loaded {
			return []byte("loaded"), nil
		}
		return nil, errors.New("not loaded")
	}
	return nil, nil
}

func TestDaemonManageCommands(t *testing.T) {
	dir := t.TempDir()
	plistPath := filepath.Join(dir, "LaunchAgents", "com.0froq.termcast.plist")
	logPath := filepath.Join(dir, "Logs", "termcast", "daemon.log")
	fr := &fakeRunner{}
	mgr := launchd.New(launchd.Options{
		PlistPath: plistPath, LogPath: logPath, ExecPath: "/bin/termcast", Runner: fr, UID: 501,
	})
	run := func(args ...string) (int, string, string) {
		var out, errBuf bytes.Buffer
		code := Run(args, Options{Stdout: &out, Stderr: &errBuf, Launchd: mgr})
		return code, out.String(), errBuf.String()
	}

	code, out, errOut := run("daemon", "status")
	if code != 0 || errOut != "" {
		t.Fatalf("status before = %d, %q, %q", code, out, errOut)
	}
	want := "LaunchAgent: " + plistPath + "\ninstalled: no\nloaded: no\n"
	if out != want {
		t.Errorf("status before = %q, want %q", out, want)
	}

	code, out, errOut = run("daemon", "install")
	if code != 0 || errOut != "" || out != "installed LaunchAgent "+plistPath+"\n" {
		t.Errorf("install = %d, %q, %q", code, out, errOut)
	}
	if _, err := os.Stat(plistPath); err != nil {
		t.Errorf("plist not created: %v", err)
	}
	if len(fr.calls) == 0 || !strings.Contains(strings.Join(fr.calls, "\n"), "bootstrap gui/501 "+plistPath) {
		t.Errorf("install runner calls = %v", fr.calls)
	}

	fr.loaded = true
	code, out, errOut = run("daemon", "status")
	if code != 0 || !strings.Contains(out, "installed: yes\nloaded: yes\n") {
		t.Errorf("status loaded = %d, %q, %q", code, out, errOut)
	}

	code, out, errOut = run("daemon", "uninstall")
	if code != 0 || errOut != "" || out != "uninstalled LaunchAgent "+plistPath+"\n" {
		t.Errorf("uninstall = %d, %q, %q", code, out, errOut)
	}
	if _, err := os.Stat(plistPath); !os.IsNotExist(err) {
		t.Errorf("plist should be removed, stat err = %v", err)
	}
}

func TestShellManageCommands(t *testing.T) {
	dir := t.TempDir()
	rcPath := filepath.Join(dir, ".zshrc")
	snippetPath := filepath.Join(dir, "shell.zsh")
	mgr, err := shell.New(shell.Options{Shell: "zsh", RCPath: rcPath, SnippetPath: snippetPath})
	if err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) (int, string, string) {
		var out, errBuf bytes.Buffer
		code := Run(args, Options{Stdout: &out, Stderr: &errBuf, Shell: mgr})
		return code, out.String(), errBuf.String()
	}

	code, out, errOut := run("shell", "status")
	if code != 0 || errOut != "" || !strings.Contains(out, "installed: no\n") {
		t.Fatalf("status before = %d, %q, %q", code, out, errOut)
	}
	code, out, errOut = run("shell", "install")
	if code != 0 || errOut != "" || !strings.Contains(out, "installed zsh shell integration in "+rcPath) {
		t.Fatalf("install = %d, %q, %q", code, out, errOut)
	}
	code, out, errOut = run("shell", "status")
	if code != 0 || errOut != "" || !strings.Contains(out, "installed: yes\n") {
		t.Fatalf("status after = %d, %q, %q", code, out, errOut)
	}
	code, out, errOut = run("shell", "uninstall")
	if code != 0 || errOut != "" || !strings.Contains(out, "removed zsh shell integration from "+rcPath) {
		t.Fatalf("uninstall = %d, %q, %q", code, out, errOut)
	}
	if _, err := os.Stat(snippetPath); !os.IsNotExist(err) {
		t.Fatalf("snippet still exists, stat err = %v", err)
	}
}
