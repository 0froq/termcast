package doctor

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/0froq/termcast/internal/apps"
	"github.com/0froq/termcast/internal/launchd"
	"github.com/0froq/termcast/internal/store"
)

func healthyOptions(t *testing.T) (Options, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("TERM", "xterm-ghostty")
	t.Setenv("COLORTERM", "truecolor")
	t.Setenv("TERM_PROGRAM", "ghostty")
	cfgDir := filepath.Join(home, ".config", "termcast")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(cfgDir, "config.toml")
	if err := os.WriteFile(cfgPath, []byte("[general]\ncwd_from_terminal = true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(home, "Library", "Application Support", "termcast", "termcast.db")
	st, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := apps.SyncStore(st, []apps.App{{Path: "/Applications/Demo.app", Name: "Demo"}}, time.Unix(1_700_000_000, 0)); err != nil {
		st.Close()
		t.Fatal(err)
	}
	st.Close()
	return Options{
		Version:    "test",
		ConfigPath: cfgPath,
		LookPath: func(name string) (string, error) {
			return "/usr/bin/" + name, nil
		},
		PingDaemon: func(path string, timeout time.Duration) (string, error) {
			return "pong", nil
		},
		LaunchdStatus: func(ctx context.Context) (launchd.Status, error) {
			return launchd.Status{Installed: true, Loaded: true, PlistPath: filepath.Join(home, "plist")}, nil
		},
	}, home
}

func TestRunHealthy(t *testing.T) {
	opts, _ := healthyOptions(t)
	checks := Run(context.Background(), opts)
	for _, c := range checks {
		if c.Status == Fail {
			t.Errorf("unexpected failure %s: %s", c.Name, c.Detail)
		}
	}
	if HasFailures(checks) {
		t.Fatal("HasFailures = true for healthy setup")
	}
	text := Format(checks)
	if !strings.Contains(text, "termcast doctor test") || !strings.Contains(text, "daemon") || !strings.Contains(text, "online") {
		t.Errorf("Format = %q", text)
	}
}

func TestRunDetectsProblems(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("TERM", "dumb")
	t.Setenv("COLORTERM", "")
	t.Setenv("TERM_PROGRAM", "")
	cfgDir := filepath.Join(home, ".config", "termcast")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	badConfig := filepath.Join(cfgDir, "config.toml")
	if err := os.WriteFile(badConfig, []byte("[currency]\nprimary = \"US\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Make the DB path a directory so opening fails.
	dbPath := filepath.Join(home, "Library", "Application Support", "termcast", "termcast.db")
	if err := os.MkdirAll(dbPath, 0o755); err != nil {
		t.Fatal(err)
	}
	opts := Options{
		Version:    "test",
		ConfigPath: badConfig,
		LookPath: func(name string) (string, error) {
			if name == "open" || name == "mdfind" {
				return "/usr/bin/" + name, nil
			}
			return "", os.ErrNotExist
		},
		PingDaemon: func(path string, timeout time.Duration) (string, error) {
			return "", os.ErrNotExist
		},
		LaunchdStatus: func(ctx context.Context) (launchd.Status, error) {
			return launchd.Status{Installed: false, Loaded: false}, nil
		},
	}
	checks := Run(context.Background(), opts)
	byName := map[string]Check{}
	for _, c := range checks {
		byName[c.Name] = c
	}
	if byName["config"].Status != Fail {
		t.Errorf("config = %+v, want Fail", byName["config"])
	}
	if byName["store"].Status != Fail {
		t.Errorf("store = %+v, want Fail", byName["store"])
	}
	if byName["daemon"].Status != Warn {
		t.Errorf("daemon = %+v, want Warn", byName["daemon"])
	}
	if byName["terminal"].Status != Warn {
		t.Errorf("terminal = %+v, want Warn", byName["terminal"])
	}
	if byName["commands"].Status != Warn {
		t.Errorf("commands = %+v, want Warn", byName["commands"])
	}
	if !HasFailures(checks) {
		t.Fatal("HasFailures = false, want true")
	}
	if text := Format(checks); !strings.Contains(text, "config") || !strings.Contains(text, "failures") {
		t.Errorf("Format = %q", text)
	}
}
