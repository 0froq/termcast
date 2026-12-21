package scripts

// Metadata parsing and execution tests use fakes only.
import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeScript(t *testing.T, dir, name, body string, mode os.FileMode) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), mode); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestScanDirsAndMetadata(t *testing.T) {
	dir := t.TempDir()
	openPath := writeScript(t, dir, "open-project.sh", `#!/bin/bash
# @termcast.title Open Project
# @termcast.description Open a project in the editor
# @termcast.mode inline
# @termcast.icon 📁
# @termcast.argument1 { "type": "text", "placeholder": "Project name" }
# @termcast.argument2 { "type": "text", "placeholder": "Optional" }
echo hi
`, 0o755)
	writeScript(t, dir, "full.sh", `#!/bin/bash
# @termcast.title Full Output
# @termcast.mode fullOutput
echo full
`, 0o755)
	writeScript(t, dir, "silent.sh", `#!/bin/bash
# @termcast.title Silent Script
echo silent
`, 0o755)
	writeScript(t, dir, "non-exec.sh", `#!/bin/bash
# @termcast.title Non Exec
echo no
`, 0o644)
	// A script inside a subdirectory is not scanned (one level of dirs only).
	writeScript(t, filepath.Join(dir, "sub"), "nested.sh", `#!/bin/bash
# @termcast.title Nested
`, 0o755)

	scripts, err := ScanDirs([]string{dir, filepath.Join(dir, "missing")})
	if err != nil {
		t.Fatal(err)
	}
	if len(scripts) != 3 {
		t.Fatalf("ScanDirs = %+v, want 3", scripts)
	}
	byTitle := map[string]Script{}
	for _, s := range scripts {
		byTitle[s.Title] = s
	}
	op, ok := byTitle["Open Project"]
	if !ok {
		t.Fatalf("missing Open Project in %+v", scripts)
	}
	if op.Path != openPath || op.Description != "Open a project in the editor" || op.Mode != "inline" || op.Icon != "📁" {
		t.Errorf("Open Project = %+v", op)
	}
	if len(op.Arguments) != 2 || op.Arguments[0].Placeholder != "Project name" || op.Arguments[1].Placeholder != "Optional" {
		t.Errorf("arguments = %+v", op.Arguments)
	}
	if got := byTitle["Full Output"].Mode; got != "fullOutput" {
		t.Errorf("Full Output mode = %q", got)
	}
	if got := byTitle["Silent Script"].Mode; got != "silent" {
		t.Errorf("Silent Script default mode = %q, want silent", got)
	}
}

func TestScanDirsKeepsValidScriptsAndReportsErrors(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "a_good.sh", `#!/bin/bash
# @termcast.title Good
echo ok
`, 0o755)
	writeScript(t, dir, "b_bad.sh", `#!/bin/bash
# @termcast.mode bogus
echo bad
`, 0o755)
	list, err := ScanDirs([]string{dir})
	if len(list) != 1 || list[0].Title != "Good" {
		t.Fatalf("ScanDirs mixed = %+v, want Good kept", list)
	}
	if err == nil || !strings.Contains(err.Error(), "b_bad.sh") {
		t.Errorf("ScanDirs mixed err = %v, want b_bad.sh error", err)
	}
}

func TestParseScriptFallbacksAndErrors(t *testing.T) {
	s, err := ParseScript("/tmp/untitled.sh", strings.NewReader("#!/bin/sh\n# @termcast.description hi\necho x\n"))
	if err != nil {
		t.Fatal(err)
	}
	if s.Title != "untitled" || s.Description != "hi" || s.Mode != "silent" {
		t.Errorf("fallback script = %+v", s)
	}
	if _, err := ParseScript("/tmp/bad.sh", strings.NewReader("# @termcast.mode bogus\n")); err == nil {
		t.Error("invalid mode: expected error")
	}
	if _, err := ParseScript("/tmp/bad.sh", strings.NewReader("# @termcast.argument1 not json\n")); err == nil {
		t.Error("invalid argument JSON: expected error")
	}
	// Metadata after the first code line is ignored.
	s, err = ParseScript("/tmp/late.sh", strings.NewReader("# @termcast.title Early\necho x\n# @termcast.title Late\n"))
	if err != nil || s.Title != "Early" {
		t.Errorf("late metadata script = %+v, %v", s, err)
	}
}

func TestExecuteAndOSExec(t *testing.T) {
	var gotDir, gotName string
	var gotArgs []string
	fake := func(ctx context.Context, dir, name string, args ...string) (string, string, int, error) {
		gotDir, gotName, gotArgs = dir, name, append([]string(nil), args...)
		return "hello\n", "", 0, nil
	}
	s := Script{Path: "/scripts/open.sh", Mode: "inline"}
	res := Execute(context.Background(), s, []string{"a", "b"}, "/work", fake)
	if res.Stdout != "hello\n" || res.Stderr != "" || res.ExitCode != 0 || res.Err != nil {
		t.Errorf("Execute success = %+v", res)
	}
	if gotDir != "/work" || gotName != "/scripts/open.sh" || strings.Join(gotArgs, ",") != "a,b" {
		t.Errorf("exec call = dir %q name %q args %v", gotDir, gotName, gotArgs)
	}

	fail := func(ctx context.Context, dir, name string, args ...string) (string, string, int, error) {
		return "", "boom\n", 2, nil
	}
	res = Execute(context.Background(), s, nil, "", fail)
	if res.ExitCode != 2 || res.Stderr != "boom\n" || res.Err != nil {
		t.Errorf("Execute nonzero = %+v", res)
	}

	dir := t.TempDir()
	stdout, stderr, code, err := OSExec(context.Background(), dir, "/bin/sh", "-c", "pwd; echo err >&2; exit 3")
	if err != nil || code != 3 || !strings.Contains(stderr, "err") || strings.TrimSpace(stdout) == "" {
		t.Errorf("OSExec = stdout=%q stderr=%q code=%d err=%v", stdout, stderr, code, err)
	}
}
