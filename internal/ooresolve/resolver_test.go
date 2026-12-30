package ooresolve

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/trimwork/oo/rules"
)

func writeConfig(t *testing.T, dir, body string) string {
	t.Helper()
	path := filepath.Join(dir, "oo-config.toml")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestResolvePortWithoutOOCommand(t *testing.T) {
	dir := t.TempDir()
	r := &Resolver{Cwd: dir, ConfigPath: filepath.Join(dir, "missing.toml")}
	plan, ok, err := r.Resolve(":3000")
	if err != nil || !ok {
		t.Fatalf("Resolve(:3000) = %+v, %v, %v", plan, ok, err)
	}
	if plan.Rule != "port" || plan.Target.Kind != rules.KindURL || plan.Target.URL != "http://localhost:3000" {
		t.Fatalf("plan = %+v, want port URL", plan)
	}
	if plan.Handler != "browser" || plan.Display != "http://localhost:3000" {
		t.Fatalf("handler=%q display=%q", plan.Handler, plan.Display)
	}
}

func TestResolveCustomRuleAndHandlers(t *testing.T) {
	dir := t.TempDir()
	cfg := writeConfig(t, dir, `
[[rule]]
name = "linear"
match = '^ABC-(\d+)$'
url = "https://linear.app/team/issue/{1}"

[handlers]
browser = "Safari"
`)
	r := &Resolver{Cwd: dir, ConfigPath: cfg}
	plan, ok, err := r.Resolve("ABC-42")
	if err != nil || !ok {
		t.Fatalf("Resolve(ABC-42) = %+v, %v, %v", plan, ok, err)
	}
	if plan.Rule != "linear" || plan.Target.URL != "https://linear.app/team/issue/42" || plan.Handler != "browser" {
		t.Fatalf("plan = %+v", plan)
	}
	if plan.Handlers.Browser != "Safari" {
		t.Fatalf("handlers = %+v, want Safari", plan.Handlers)
	}
}

func TestResolvePathLine(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "app.ts")
	if err := os.WriteFile(file, []byte("line\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := &Resolver{Cwd: dir, ConfigPath: filepath.Join(dir, "missing.toml")}
	plan, ok, err := r.Resolve("app.ts:12")
	if err != nil || !ok {
		t.Fatalf("Resolve(app.ts:12) = %+v, %v, %v", plan, ok, err)
	}
	if plan.Rule != "path-line" || plan.Target.Kind != rules.KindPath || plan.Target.Path != file || plan.Target.Line != 12 {
		t.Fatalf("target = %+v, rule = %q", plan.Target, plan.Rule)
	}
	if plan.Handler != "editor" || plan.Display != file+":12" {
		t.Fatalf("handler=%q display=%q", plan.Handler, plan.Display)
	}
}

func TestResolveCommandRule(t *testing.T) {
	dir := t.TempDir()
	cfg := writeConfig(t, dir, `
[[rule]]
name = "standup"
match = '^standup$'
cmd = ["echo", "hi"]
`)
	r := &Resolver{Cwd: dir, ConfigPath: cfg}
	plan, ok, err := r.Resolve("standup")
	if err != nil || !ok {
		t.Fatalf("Resolve(standup) = %+v, %v, %v", plan, ok, err)
	}
	if plan.Rule != "standup" || plan.Target.Kind != rules.KindCmd || plan.Handler != "cmd" || plan.Display != "echo hi" {
		t.Fatalf("plan = %+v", plan)
	}
}

func TestResolveNoMatchAndInvalidConfig(t *testing.T) {
	dir := t.TempDir()
	r := &Resolver{Cwd: dir, ConfigPath: filepath.Join(dir, "missing.toml")}
	if plan, ok, err := r.Resolve("zzz"); err != nil || ok || plan.Display != "" {
		t.Fatalf("no match = %+v, %v, %v", plan, ok, err)
	}
	bad := writeConfig(t, dir, "not = [valid")
	r.ConfigPath = bad
	if _, ok, err := r.Resolve(":3000"); err == nil || ok {
		t.Fatalf("invalid config = ok %v err %v, want error", ok, err)
	}
}
