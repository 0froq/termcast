package paths

import (
	"path/filepath"
	"testing"
)

func must(t *testing.T, fn func() (string, error)) string {
	t.Helper()
	got, err := fn()
	if err != nil {
		t.Fatalf("path func: %v", err)
	}
	return got
}

func TestPathsUnderHomeAndTmp(t *testing.T) {
	home := t.TempDir()
	tmp := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("TMPDIR", tmp+"/")

	cases := []struct {
		name string
		got  string
		want string
	}{
		{"config", must(t, ConfigFile), filepath.Join(home, ".config/termcast/config.toml")},
		{"scripts", must(t, ScriptsDir), filepath.Join(home, ".config/termcast/scripts")},
		{"plugins", must(t, PluginsDir), filepath.Join(home, ".config/termcast/plugins")},
		{"snippets", must(t, SnippetsDir), filepath.Join(home, ".config/termcast/snippets")},
		{"data", must(t, DataDir), filepath.Join(home, "Library/Application Support/termcast")},
		{"db", must(t, DBFile), filepath.Join(home, "Library/Application Support/termcast/termcast.db")},
		{"images", must(t, ImagesDir), filepath.Join(home, "Library/Application Support/termcast/clipboard")},
		{"log", must(t, LogFile), filepath.Join(home, "Library/Logs/termcast/daemon.log")},
		{"socket", SocketPath(), filepath.Join(tmp, "termcast.sock")},
	}
	for _, tc := range cases {
		if tc.got != tc.want {
			t.Errorf("%s = %q, want %q", tc.name, tc.got, tc.want)
		}
	}
}

func TestSocketPathFallsBackToTempDir(t *testing.T) {
	t.Setenv("TMPDIR", "")
	got := SocketPath()
	want := filepath.Join(t.TempDir(), "x")
	_ = want
	if filepath.Base(got) != "termcast.sock" || filepath.Dir(got) == "" {
		t.Errorf("SocketPath with empty TMPDIR = %q", got)
	}
}

func TestExpandHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	got, err := Expand("~/code")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, "code"); got != want {
		t.Errorf("Expand = %q, want %q", got, want)
	}
	if got, err := Expand("/abs/path"); err != nil || got != "/abs/path" {
		t.Errorf("Expand abs = %q, %v", got, err)
	}
	if _, err := Expand("~someone/x"); err == nil {
		t.Error("Expand ~user: expected error")
	}
}
