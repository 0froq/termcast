package plugins

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseManifestDefaultsAndModeInference(t *testing.T) {
	m, err := ParseManifest("/plugins/demo.toml", []byte(`
name = "Demo"
command = "python3"
args = ["plugin.py"]
`))
	if err != nil {
		t.Fatal(err)
	}
	if m.ID != "demo" || m.Name != "Demo" || m.Command != "python3" {
		t.Errorf("manifest = %+v", m)
	}
	if m.Mode != ModeRoot || m.Prefix != "" || !m.Enabled || m.TimeoutMS != DefaultTimeoutMS {
		t.Errorf("defaults = %+v", m)
	}
	if !m.SupportsRoot() || m.SupportsPrefix() {
		t.Errorf("root capabilities wrong for %+v", m)
	}

	prefixed, err := ParseManifest("/plugins/My_Plugin.toml", []byte(`
name = "Prefixed"
command = "sh"
prefix = "MP"
enabled = false
timeout_ms = 250
`))
	if err != nil {
		t.Fatal(err)
	}
	if prefixed.ID != "my_plugin" || prefixed.Mode != ModePrefix || prefixed.Prefix != "mp" {
		t.Errorf("prefixed manifest = %+v", prefixed)
	}
	if prefixed.Enabled || prefixed.TimeoutMS != 250 {
		t.Errorf("explicit flags = %+v", prefixed)
	}
	if !prefixed.SupportsPrefix() || prefixed.SupportsRoot() {
		t.Errorf("prefix capabilities wrong for %+v", prefixed)
	}

	both, err := ParseManifest("/plugins/both.toml", []byte(`
name = "Both"
command = "sh"
mode = "both"
prefix = "bo"
`))
	if err != nil {
		t.Fatal(err)
	}
	if !both.SupportsRoot() || !both.SupportsPrefix() {
		t.Errorf("both capabilities wrong for %+v", both)
	}
}

func TestParseManifestExpandsPaths(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	m, err := ParseManifest("/plugins/demo.toml", []byte(`
name = "Demo"
command = "~/bin/plugin"
args = ["~/data/a.json", "--flag"]
`))
	if err != nil {
		t.Fatal(err)
	}
	if m.Command != filepath.Join(home, "bin/plugin") {
		t.Errorf("command = %q", m.Command)
	}
	if len(m.Args) != 2 || m.Args[0] != filepath.Join(home, "data/a.json") || m.Args[1] != "--flag" {
		t.Errorf("args = %v", m.Args)
	}
}

func TestParseManifestRejectsInvalidValues(t *testing.T) {
	cases := map[string]struct {
		path string
		body string
		want string
	}{
		"bad toml":          {"/p/demo.toml", "name = ", "toml"},
		"bad filename":      {"/p/bad.name.toml", "name = \"X\"\ncommand = \"sh\"\n", "filename"},
		"missing name":      {"/p/demo.toml", "command = \"sh\"\n", "name is required"},
		"missing command":   {"/p/demo.toml", "name = \"X\"\n", "command is required"},
		"bad mode":          {"/p/demo.toml", "name = \"X\"\ncommand = \"sh\"\nmode = \"wat\"\n", "must be root"},
		"root with prefix":  {"/p/demo.toml", "name = \"X\"\ncommand = \"sh\"\nmode = \"root\"\nprefix = \"x\"\n", "prefix requires"},
		"prefix no prefix":  {"/p/demo.toml", "name = \"X\"\ncommand = \"sh\"\nmode = \"prefix\"\n", "requires a prefix"},
		"bad prefix":        {"/p/demo.toml", "name = \"X\"\ncommand = \"sh\"\nprefix = \"has space\"\n", "must match"},
		"timeout too small": {"/p/demo.toml", "name = \"X\"\ncommand = \"sh\"\ntimeout_ms = 10\n", "timeout_ms"},
		"timeout too big":   {"/p/demo.toml", "name = \"X\"\ncommand = \"sh\"\ntimeout_ms = 99999\n", "timeout_ms"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseManifest(tc.path, []byte(tc.body)); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %v, want containing %q", err, tc.want)
			}
		})
	}
}

func TestScanDirsKeepsValidManifestsAndReportsErrors(t *testing.T) {
	dir := t.TempDir()
	write := func(path, body string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(dir, "good.toml"), "name = \"Good\"\ncommand = \"python3\"\n")
	write(filepath.Join(dir, "disabled.toml"), "name = \"Off\"\ncommand = \"sh\"\nenabled = false\n")
	write(filepath.Join(dir, "bad.toml"), "name = \"Bad\"\n")
	write(filepath.Join(dir, "nested", "deep.toml"), "name = \"Deep\"\ncommand = \"sh\"\n")
	write(filepath.Join(dir, "notes.txt"), "ignored")

	got, err := ScanDirs([]string{dir, filepath.Join(dir, "missing")})
	if err == nil || !strings.Contains(err.Error(), "bad.toml") {
		t.Fatalf("ScanDirs err = %v, want bad.toml error", err)
	}
	if len(got) != 2 || got[0].Name != "Good" || got[1].Name != "Off" {
		t.Fatalf("ScanDirs = %+v, want sorted Good and Off", got)
	}
	active := Active(got)
	if len(active) != 1 || active[0].ID != "good" {
		t.Fatalf("Active = %+v, want only good", active)
	}
}

func TestScanDirsRejectsDuplicateIDsAcrossDirs(t *testing.T) {
	one, two := t.TempDir(), t.TempDir()
	for _, dir := range []string{one, two} {
		if err := os.WriteFile(filepath.Join(dir, "dup.toml"), []byte("name = \"Dup\"\ncommand = \"sh\"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := ScanDirs([]string{one, two})
	if err == nil || !strings.Contains(err.Error(), "duplicate id") {
		t.Fatalf("err = %v, want duplicate id", err)
	}
	if len(got) != 1 {
		t.Fatalf("ScanDirs = %+v, want one manifest kept", got)
	}
}
