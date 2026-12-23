package shell

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newTestManager(t *testing.T) (*Manager, string, string) {
	t.Helper()
	dir := t.TempDir()
	rcPath := filepath.Join(dir, ".zshrc")
	snippetPath := filepath.Join(dir, "config", "shell.zsh")
	m, err := New(Options{Shell: "zsh", RCPath: rcPath, SnippetPath: snippetPath})
	if err != nil {
		t.Fatal(err)
	}
	return m, rcPath, snippetPath
}

func TestInstallWritesSnippetAndBlock(t *testing.T) {
	m, rcPath, snippetPath := newTestManager(t)
	if err := os.WriteFile(rcPath, []byte("export FOO=bar\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := m.Install(); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(rcPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("rc mode = %o, want 600 preserved", info.Mode().Perm())
	}
	rc, err := os.ReadFile(rcPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(rc), "export FOO=bar\n"+beginMarker+"\n") {
		t.Fatalf("rc content = %q", rc)
	}
	if !strings.Contains(string(rc), "source '"+snippetPath+"'") {
		t.Fatalf("rc source line missing snippet path: %q", rc)
	}
	snippet, err := os.ReadFile(snippetPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(snippet), "command termcast --inline") ||
		!strings.Contains(string(snippet), `_termcast_space`) {
		t.Fatalf("snippet content = %q", snippet)
	}

	// Installing twice must not duplicate the managed block.
	if err := m.Install(); err != nil {
		t.Fatal(err)
	}
	rc, _ = os.ReadFile(rcPath)
	if strings.Count(string(rc), beginMarker) != 1 || strings.Count(string(rc), endMarker) != 1 {
		t.Fatalf("rc after second install = %q", rc)
	}
	st, err := m.Status()
	if err != nil {
		t.Fatal(err)
	}
	if !st.Installed || st.RCPath != rcPath || st.SnippetPath != snippetPath {
		t.Fatalf("status = %+v", st)
	}
}

func TestInstallRefreshesExistingBlock(t *testing.T) {
	m, rcPath, _ := newTestManager(t)
	content := "before\n" + beginMarker + "\nold\n" + endMarker + "\nafter\n"
	if err := os.WriteFile(rcPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := m.Install(); err != nil {
		t.Fatal(err)
	}
	rc, _ := os.ReadFile(rcPath)
	got := string(rc)
	if !strings.HasPrefix(got, "before\n"+beginMarker+"\n") || !strings.HasSuffix(got, endMarker+"\nafter\n") {
		t.Fatalf("rc after refresh = %q", got)
	}
	if strings.Contains(got, "\nold\n") {
		t.Fatalf("old block was not replaced: %q", got)
	}
}

func TestUninstallRemovesBlockAndSnippet(t *testing.T) {
	m, rcPath, snippetPath := newTestManager(t)
	if err := os.WriteFile(rcPath, []byte("export FOO=bar\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := m.Install(); err != nil {
		t.Fatal(err)
	}
	if err := m.Uninstall(); err != nil {
		t.Fatal(err)
	}
	rc, _ := os.ReadFile(rcPath)
	if string(rc) != "export FOO=bar\n" {
		t.Fatalf("rc after uninstall = %q, want original content", rc)
	}
	if _, err := os.Stat(snippetPath); !os.IsNotExist(err) {
		t.Fatalf("snippet still exists, stat err = %v", err)
	}
	if err := m.Uninstall(); err != nil {
		t.Fatalf("second uninstall failed: %v", err)
	}
	st, err := m.Status()
	if err != nil {
		t.Fatal(err)
	}
	if st.Installed {
		t.Fatalf("status = %+v, want not installed", st)
	}
}

func TestUnsupportedShell(t *testing.T) {
	if _, err := New(Options{Shell: "powershell"}); err == nil || !strings.Contains(err.Error(), "unsupported shell") {
		t.Fatalf("unsupported shell error = %v", err)
	}
}

func TestInstallBashAndFishSnippets(t *testing.T) {
	cases := []struct {
		shell    string
		wantText string
	}{
		{"bash", "bind -x '\" \": __termcast_space'"},
		{"fish", "bind ' ' __termcast_space"},
	}
	for _, tc := range cases {
		t.Run(tc.shell, func(t *testing.T) {
			dir := t.TempDir()
			rcPath := filepath.Join(dir, "rc")
			snippetPath := filepath.Join(dir, "shell."+tc.shell)
			m, err := New(Options{Shell: tc.shell, RCPath: rcPath, SnippetPath: snippetPath})
			if err != nil {
				t.Fatal(err)
			}
			if err := m.Install(); err != nil {
				t.Fatal(err)
			}
			snippet, err := os.ReadFile(snippetPath)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(snippet), tc.wantText) || !strings.Contains(string(snippet), "termcast --inline") {
				t.Fatalf("%s snippet = %q", tc.shell, snippet)
			}
			rc, err := os.ReadFile(rcPath)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(rc), beginMarker) || !strings.Contains(string(rc), snippetPath) {
				t.Fatalf("%s rc = %q", tc.shell, rc)
			}
		})
	}
}

func TestDefaultPathsPerShell(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	cases := []struct {
		shell       string
		wantRC      string
		wantSnippet string
	}{
		{"zsh", filepath.Join(home, ".zshrc"), filepath.Join(home, ".config", "termcast", "shell.zsh")},
		{"bash", filepath.Join(home, ".bashrc"), filepath.Join(home, ".config", "termcast", "shell.bash")},
		{"fish", filepath.Join(home, ".config", "fish", "config.fish"), filepath.Join(home, ".config", "termcast", "shell.fish")},
	}
	for _, tc := range cases {
		m, err := New(Options{Shell: tc.shell})
		if err != nil {
			t.Fatalf("New(%s): %v", tc.shell, err)
		}
		if m.RCPath() != tc.wantRC || m.SnippetPath() != tc.wantSnippet {
			t.Errorf("%s paths = %q / %q, want %q / %q", tc.shell, m.RCPath(), m.SnippetPath(), tc.wantRC, tc.wantSnippet)
		}
		if m.ShellName() != tc.shell {
			t.Errorf("ShellName = %q, want %q", m.ShellName(), tc.shell)
		}
	}
}
