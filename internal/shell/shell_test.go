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
	if !strings.Contains(string(snippet), "shell panel") ||
		!strings.Contains(string(snippet), "shell run") ||
		!strings.Contains(string(snippet), `_termcast_pre_redraw`) {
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
	if _, err := New(Options{Shell: "fish"}); err == nil || !strings.Contains(err.Error(), "unsupported shell") {
		t.Fatalf("unsupported shell error = %v", err)
	}
}
