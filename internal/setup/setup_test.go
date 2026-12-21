package setup

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func testOptions(t *testing.T) (Options, string) {
	t.Helper()
	t.Setenv("ZDOTDIR", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	root := t.TempDir()
	home := filepath.Join(root, "home")
	apps := filepath.Join(root, "Applications")
	for _, dir := range []string{home, filepath.Join(apps, "Ghostty.app"), filepath.Join(apps, "Rex.app")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return Options{
		Home:       home,
		Executable: "/opt/termcast/termcast",
		Shell:      "/bin/zsh",
		AppsDir:    apps,
	}, root
}

func TestRunWritesShellGhosttyAndRex(t *testing.T) {
	opts, root := testOptions(t)
	rcPath := filepath.Join(opts.Home, ".zshrc")
	if err := os.WriteFile(rcPath, []byte("export FOO=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := Run(opts)
	if err != nil {
		t.Fatal(err)
	}
	if !res.ShellChanged || !res.GhosttyChanged || !res.RexChanged {
		t.Fatalf("result = %+v, want all changed", res)
	}
	rc, _ := os.ReadFile(rcPath)
	for _, want := range []string{
		"export FOO=1",
		"# >>> termcast >>>",
		"alias tc=",
		"/opt/termcast/termcast",
		"GHOSTTY_QUICK_TERMINAL",
		"REX_BIN_DIR/rex",
		"quick-terminal",
	} {
		if !strings.Contains(string(rc), want) {
			t.Errorf("shell rc missing %q:\n%s", want, rc)
		}
	}
	ghostty := filepath.Join(opts.Home, ".config", "ghostty", "config")
	gh, err := os.ReadFile(ghostty)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(gh), "toggle_quick_terminal") {
		t.Errorf("ghostty config = %q", gh)
	}
	rexPath := filepath.Join(opts.Home, "Library", "Application Support", "com.superlogical.rex", "Shortcuts", "shortcuts.json")
	rexData, err := os.ReadFile(rexPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rexData), `"client.quick_terminal.toggle"`) || !strings.Contains(string(rexData), "cmd+`") {
		t.Errorf("rex shortcuts = %s", rexData)
	}

	// Second run must be idempotent.
	res2, err := Run(opts)
	if err != nil {
		t.Fatal(err)
	}
	if res2.ShellChanged || res2.GhosttyChanged || res2.RexChanged {
		t.Fatalf("second run = %+v, want unchanged", res2)
	}
	rc2, _ := os.ReadFile(rcPath)
	if strings.Count(string(rc2), "# >>> termcast >>>") != 1 {
		t.Errorf("shell block duplicated:\n%s", rc2)
	}
	_ = root
}

func TestGhosttyKeepsExistingQuickTerminalBinding(t *testing.T) {
	opts, _ := testOptions(t)
	cfg := filepath.Join(opts.Home, ".config", "ghostty", "config")
	if err := os.MkdirAll(filepath.Dir(cfg), 0o755); err != nil {
		t.Fatal(err)
	}
	original := "keybind = global:cmd+;=toggle_quick_terminal\n"
	if err := os.WriteFile(cfg, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := Run(opts)
	if err != nil {
		t.Fatal(err)
	}
	if res.GhosttyChanged {
		t.Fatalf("ghostty changed = true, note %q", res.GhosttyNote)
	}
	got, _ := os.ReadFile(cfg)
	if string(got) != original {
		t.Errorf("ghostty config = %q, want unchanged", got)
	}
}

func TestRexPreservesExistingShortcutAndBindings(t *testing.T) {
	opts, _ := testOptions(t)
	rexPath := filepath.Join(opts.Home, "Library", "Application Support", "com.superlogical.rex", "Shortcuts", "shortcuts.json")
	if err := os.MkdirAll(filepath.Dir(rexPath), 0o755); err != nil {
		t.Fatal(err)
	}
	original := "{\"version\":1,\"layer\":{\"name\":\"settings\",\"bindings\":[{\"action\":\"pane.split.auto\",\"keys\":[\"cmd+\\\\\"],\"source\":\"settings\"},{\"action\":\"client.quick_terminal.toggle\",\"keys\":[\"cmd+`\"],\"source\":\"settings\"}],\"removals\":[]},\"migrations\":[]}" + "\n"
	if err := os.WriteFile(rexPath, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := Run(opts)
	if err != nil {
		t.Fatal(err)
	}
	if res.RexChanged {
		t.Fatalf("rex changed = true, note %q", res.RexNote)
	}
	got, _ := os.ReadFile(rexPath)
	if string(got) != original {
		t.Errorf("shortcuts.json changed:\n%s", got)
	}
}

func TestRexAddsBindingPreservingOthers(t *testing.T) {
	opts, _ := testOptions(t)
	rexPath := filepath.Join(opts.Home, "Library", "Application Support", "com.superlogical.rex", "Shortcuts", "shortcuts.json")
	if err := os.MkdirAll(filepath.Dir(rexPath), 0o755); err != nil {
		t.Fatal(err)
	}
	original := "{\"version\":1,\"layer\":{\"name\":\"settings\",\"bindings\":[{\"action\":\"pane.split.auto\",\"keys\":[\"cmd+\\\\\"],\"source\":\"settings\"}],\"removals\":[]},\"migrations\":[]}"
	if err := os.WriteFile(rexPath, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := Run(opts)
	if err != nil {
		t.Fatal(err)
	}
	if !res.RexChanged {
		t.Fatalf("rex changed = false")
	}
	got, err := os.ReadFile(rexPath)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(got, &doc); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, got)
	}
	layer := doc["layer"].(map[string]any)
	bindings := layer["bindings"].([]any)
	if len(bindings) != 2 {
		t.Fatalf("bindings = %#v, want 2", bindings)
	}
	actions := map[string]bool{}
	for _, b := range bindings {
		actions[b.(map[string]any)["action"].(string)] = true
	}
	if !actions["pane.split.auto"] || !actions["client.quick_terminal.toggle"] {
		t.Errorf("actions = %v", actions)
	}
}

func TestDryRunDoesNotWrite(t *testing.T) {
	opts, _ := testOptions(t)
	opts.DryRun = true
	rcPath := filepath.Join(opts.Home, ".zshrc")
	if err := os.WriteFile(rcPath, []byte("export FOO=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := Run(opts)
	if err != nil {
		t.Fatal(err)
	}
	if !res.DryRun || (!res.ShellChanged && !res.GhosttyChanged && !res.RexChanged) {
		t.Fatalf("result = %+v, want dry-run changes reported", res)
	}
	rc, _ := os.ReadFile(rcPath)
	if string(rc) != "export FOO=1\n" {
		t.Errorf("dry-run changed rc:\n%s", rc)
	}
	if _, err := os.Stat(filepath.Join(opts.Home, ".config", "ghostty", "config")); !os.IsNotExist(err) {
		t.Errorf("dry-run created ghostty config, stat err = %v", err)
	}
	if _, err := os.Stat(filepath.Join(opts.Home, "Library", "Application Support", "com.superlogical.rex", "Shortcuts", "shortcuts.json")); !os.IsNotExist(err) {
		t.Errorf("dry-run created rex shortcuts, stat err = %v", err)
	}
}

func TestGeneratedShellHook(t *testing.T) {
	zsh, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("zsh not available")
	}
	root := t.TempDir()
	home := filepath.Join(root, "home")
	apps := filepath.Join(root, "Applications")
	binDir := filepath.Join(root, "bin")
	rexBin := filepath.Join(root, "rexbin")
	for _, dir := range []string{home, apps, binDir, rexBin} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	exe := filepath.Join(binDir, "termcast")
	if err := os.WriteFile(exe, []byte("#!/bin/sh\nprintf 'termcast %s\\n' \"$*\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	rex := filepath.Join(rexBin, "rex")
	if err := os.WriteFile(rex, []byte("#!/bin/sh\nif [ -n \"$FAKE_REX_QUICK\" ]; then\n  printf '{\"label\": \"quick-terminal\"}\\n'\nelse\n  printf '{\"label\": \"other\"}\\n'\nfi\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	opts := Options{Home: home, Executable: exe, Shell: "/bin/zsh", AppsDir: apps}
	if _, err := Run(opts); err != nil {
		t.Fatal(err)
	}
	run := func(extraEnv ...string) string {
		t.Helper()
		cmd := exec.Command(zsh, "-i", "-c", "tc")
		env := []string{"HOME=" + home, "ZDOTDIR=" + home, "SHELL=/bin/zsh", "PATH=" + os.Getenv("PATH")}
		env = append(env, extraEnv...)
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("zsh: %v\n%s", err, out)
		}
		return string(out)
	}
	if out := run(); !strings.Contains(out, "termcast --cwd ") {
		t.Errorf("tc alias output = %q", out)
	}
	if out := run("GHOSTTY_QUICK_TERMINAL=1"); !strings.Contains(out, "termcast --cwd ") {
		t.Errorf("ghostty quick terminal hook output = %q", out)
	}
	// In quick terminal the hook should replace the interactive command.
	cmd := exec.Command(zsh, "-i", "-c", "echo reached-shell")
	cmd.Env = []string{"HOME=" + home, "ZDOTDIR=" + home, "SHELL=/bin/zsh", "PATH=" + os.Getenv("PATH"), "GHOSTTY_QUICK_TERMINAL=1"}
	out, _ := cmd.CombinedOutput()
	if strings.Contains(string(out), "reached-shell") {
		t.Errorf("ghostty quick terminal hook did not exit: %q", out)
	}
	cmd = exec.Command(zsh, "-i", "-c", "echo reached-shell")
	cmd.Env = []string{"HOME=" + home, "ZDOTDIR=" + home, "SHELL=/bin/zsh", "PATH=" + os.Getenv("PATH"),
		"REX_BLOCK=block:x", "REX_BIN_DIR=" + rexBin, "FAKE_REX_QUICK=1"}
	out, _ = cmd.CombinedOutput()
	if strings.Contains(string(out), "reached-shell") {
		t.Errorf("rex quick terminal hook did not exit: %q", out)
	}
	cmd = exec.Command(zsh, "-i", "-c", "echo reached-shell")
	cmd.Env = []string{"HOME=" + home, "ZDOTDIR=" + home, "SHELL=/bin/zsh", "PATH=" + os.Getenv("PATH"),
		"REX_BLOCK=block:x", "REX_BIN_DIR=" + rexBin}
	out, _ = cmd.CombinedOutput()
	if !strings.Contains(string(out), "reached-shell") {
		t.Errorf("normal rex shell was intercepted: %q", out)
	}
}
