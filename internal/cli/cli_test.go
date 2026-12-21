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
	"github.com/0froq/termcast/internal/setup"
)

func TestParseArgs(t *testing.T) {
	cases := []struct {
		args    []string
		kind    commandKind
		cwd     string
		config  string
		wantErr string
	}{
		{args: nil, kind: cmdTUI},
		{args: []string{"--cwd", "/x"}, kind: cmdTUI, cwd: "/x"},
		{args: []string{"--cwd=/y"}, kind: cmdTUI, cwd: "/y"},
		{args: []string{"--config", "/c.toml"}, kind: cmdTUI, config: "/c.toml"},
		{args: []string{"--config=/d.toml", "--cwd=/z"}, kind: cmdTUI, config: "/d.toml", cwd: "/z"},
		{args: []string{"daemon"}, kind: cmdDaemon},
		{args: []string{"daemon", "install"}, kind: cmdDaemonInstall},
		{args: []string{"daemon", "uninstall"}, kind: cmdDaemonUninstall},
		{args: []string{"daemon", "status"}, kind: cmdDaemonStatus},
		{args: []string{"setup"}, kind: cmdSetup},
		{args: []string{"setup", "--dry-run"}, kind: cmdSetup},
		{args: []string{"help"}, kind: cmdHelp},
		{args: []string{"--help"}, kind: cmdHelp},
		{args: []string{"version"}, kind: cmdVersion},
		{args: []string{"--version"}, kind: cmdVersion},
		{args: []string{"--bogus"}, wantErr: "unknown flag"},
		{args: []string{"--dry-run"}, wantErr: "--dry-run requires setup"},
		{args: []string{"setup", "extra"}, wantErr: "unexpected argument"},
		{args: []string{"--cwd"}, wantErr: "--cwd requires"},
		{args: []string{"--config"}, wantErr: "--config requires"},
		{args: []string{"extra"}, wantErr: "unexpected argument"},
		{args: []string{"daemon", "wat"}, wantErr: "unknown daemon command"},
		{args: []string{"daemon", "install", "extra"}, wantErr: "unexpected argument"},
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
		if got.kind != tc.kind || got.cwd != tc.cwd || got.configPath != tc.config {
			t.Errorf("parseArgs(%v) = %+v, want kind=%v cwd=%q config=%q", tc.args, got, tc.kind, tc.cwd, tc.config)
		}
	}
}

func TestRunHelpVersionAndErrors(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := Run([]string{"-h"}, Options{Stdout: &out, Stderr: &errBuf}); code != 0 {
		t.Fatalf("help exit = %d", code)
	}
	for _, want := range []string{"Usage:", "termcast daemon install", "--cwd <path>", "termcast setup", "--dry-run"} {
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

func TestRunSetupDryRun(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	apps := filepath.Join(root, "Applications")
	for _, dir := range []string{home, filepath.Join(apps, "Ghostty.app"), filepath.Join(apps, "Rex.app")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	rc := filepath.Join(home, ".zshrc")
	if err := os.WriteFile(rc, []byte("export FOO=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	code := Run([]string{"setup", "--dry-run"}, Options{
		Stdout: &out, Stderr: &errBuf,
		Setup: setup.Options{Home: home, AppsDir: apps, Shell: "/bin/zsh", Executable: "/opt/termcast/termcast"},
	})
	if code != 0 || errBuf.Len() != 0 {
		t.Fatalf("setup dry-run = code %d stderr %q", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "termcast setup (dry run)") || !strings.Contains(out.String(), "would update") {
		t.Errorf("setup output = %q", out.String())
	}
	got, _ := os.ReadFile(rc)
	if string(got) != "export FOO=1\n" {
		t.Errorf("dry-run modified rc: %q", got)
	}
}
