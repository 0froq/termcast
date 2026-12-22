package integrations

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type call struct {
	dir  string
	name string
	args []string
}

type fakeRunner struct {
	calls   []call
	respond func(dir, name string, args []string) (RunResult, error)
}

func (f *fakeRunner) fn(ctx context.Context, dir, name string, args ...string) (RunResult, error) {
	f.calls = append(f.calls, call{dir, name, append([]string(nil), args...)})
	if f.respond != nil {
		return f.respond(dir, name, args)
	}
	return RunResult{}, nil
}

func TestOOResolveAndOpen(t *testing.T) {
	f := &fakeRunner{respond: func(dir, name string, args []string) (RunResult, error) {
		if len(args) > 0 && args[0] == "--print" {
			return RunResult{Stdout: "\nfirst target\nsecond\n"}, nil
		}
		return RunResult{}, nil
	}}
	oo := NewOO("/usr/local/bin/oo", "/work", f.fn)
	target, ok, err := oo.Resolve(context.Background(), ":3000")
	if err != nil || !ok || target != "first target" {
		t.Fatalf("Resolve = %q, %v, %v", target, ok, err)
	}
	if len(f.calls) != 1 || f.calls[0].dir != "/work" || f.calls[0].name != "/usr/local/bin/oo" ||
		strings.Join(f.calls[0].args, " ") != "--print :3000" {
		t.Errorf("Resolve call = %+v", f.calls)
	}

	f.calls = nil
	if err := oo.Open(context.Background(), ":3000"); err != nil {
		t.Fatal(err)
	}
	if len(f.calls) != 1 || strings.Join(f.calls[0].args, " ") != ":3000" {
		t.Errorf("Open call = %+v", f.calls)
	}

	// No rule matched (exit 2) is not an error and not a preview.
	noMatch := &fakeRunner{respond: func(dir, name string, args []string) (RunResult, error) {
		return RunResult{ExitCode: 2, Stderr: "no rule"}, nil
	}}
	ooNo := NewOO("oo", "", noMatch.fn)
	if target, ok, err := ooNo.Resolve(context.Background(), "zzz"); ok || err != nil || target != "" {
		t.Errorf("no match Resolve = %q, %v, %v", target, ok, err)
	}
	if err := ooNo.Open(context.Background(), "zzz"); err == nil || !strings.Contains(err.Error(), "no rule") {
		t.Errorf("Open nonzero err = %v", err)
	}

	// Spawn failure surfaces as error for Resolve (caller hides the source).
	broken := &fakeRunner{respond: func(dir, name string, args []string) (RunResult, error) {
		return RunResult{}, errors.New("executable file not found")
	}}
	ooBroken := NewOO("oo", "", broken.fn)
	if _, ok, err := ooBroken.Resolve(context.Background(), ":3000"); ok || err == nil {
		t.Errorf("Resolve spawn failure = ok %v err %v", ok, err)
	}

	// Unconfigured or empty input does not run anything.
	empty := &fakeRunner{}
	if _, ok, err := NewOO("", "", empty.fn).Resolve(context.Background(), ":3000"); ok || err != nil {
		t.Errorf("empty command Resolve = %v, %v", ok, err)
	}
	if _, ok, err := NewOO("oo", "", empty.fn).Resolve(context.Background(), "  "); ok || err != nil {
		t.Errorf("empty input Resolve = %v, %v", ok, err)
	}
	if len(empty.calls) != 0 {
		t.Errorf("empty calls = %+v", empty.calls)
	}
}

const loSample = `{
  "schema_version": 1,
  "generated_at": "2026-12-21T06:10:00+08:00",
  "servers": [
    {
      "port": 3000, "host": "127.0.0.1", "url": "http://localhost:3000",
      "pid": 48213, "ppid": 48200, "process": "node", "framework": "vite",
      "cmd": "node vite --port 3000", "cwd": "/Users/me/code/spekt-feat-lod/apps/web",
      "repo": {"name": "spekt", "owner": "0froq", "root": "/Users/me/code/spekt-feat-lod", "subdir": "apps/web"},
      "branch": "feat-lod",
      "worktree": {"is_worktree": true, "name": "feat-lod", "path": "/Users/me/code/spekt-feat-lod"},
      "is_current": true, "started_at": "2026-12-21T03:57:12+08:00",
      "uptime_seconds": 7988, "system": false
    },
    {
      "port": 8787, "host": "127.0.0.1", "url": "http://localhost:8787",
      "pid": 52310, "ppid": 1, "process": "node", "framework": null,
      "cmd": "wrangler dev", "cwd": null,
      "repo": {"name": "poim", "owner": "0froq", "root": "/Users/me/code/poim", "subdir": ""},
      "branch": "main",
      "worktree": {"is_worktree": false, "name": null, "path": null},
      "is_current": false, "started_at": null,
      "uptime_seconds": 90000, "system": false
    },
    {
      "port": 9000, "process": "python", "framework": null, "url": "",
      "repo": null, "branch": null,
      "worktree": {"is_worktree": false, "name": null, "path": null},
      "uptime_seconds": null
    }
  ]
}`

func TestLOListAndDisplay(t *testing.T) {
	f := &fakeRunner{respond: func(dir, name string, args []string) (RunResult, error) {
		return RunResult{Stdout: loSample}, nil
	}}
	lo := NewLO("/mock/lo", "/work", f.fn)
	servers, err := lo.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(f.calls) != 1 || f.calls[0].dir != "/work" || f.calls[0].name != "/mock/lo" || strings.Join(f.calls[0].args, " ") != "--json" {
		t.Errorf("List call = %+v", f.calls)
	}
	if len(servers) != 3 {
		t.Fatalf("servers = %+v", servers)
	}
	s0 := servers[0]
	if s0.Port != 3000 || s0.PID != 48213 || s0.Process != "node" || s0.Framework == nil || *s0.Framework != "vite" ||
		s0.Repo == nil || s0.Repo.Name != "spekt" || s0.Repo.Owner == nil || *s0.Repo.Owner != "0froq" ||
		s0.Branch == nil || *s0.Branch != "feat-lod" || s0.Worktree == nil || !s0.Worktree.IsWorktree ||
		s0.Worktree.Name == nil || *s0.Worktree.Name != "feat-lod" || !s0.IsCurrent || s0.UptimeSeconds == nil || *s0.UptimeSeconds != 7988 {
		t.Errorf("server[0] = %+v", s0)
	}
	if s0.AppName() != "vite" || s0.RepoLabel() != "spekt [wt: feat-lod]" || s0.OpenURL() != "http://localhost:3000" || s0.Uptime() != "2h13m" {
		t.Errorf("server[0] display = app %q repo %q url %q uptime %q", s0.AppName(), s0.RepoLabel(), s0.OpenURL(), s0.Uptime())
	}
	s1 := servers[1]
	if s1.AppName() != "node" || s1.RepoLabel() != "0froq/poim (main)" || s1.Uptime() != "1d1h" {
		t.Errorf("server[1] display = app %q repo %q uptime %q", s1.AppName(), s1.RepoLabel(), s1.Uptime())
	}
	s2 := servers[2]
	if s2.AppName() != "python" || s2.RepoLabel() != "-" || s2.OpenURL() != "http://localhost:9000" || s2.Uptime() != "" {
		t.Errorf("server[2] display = app %q repo %q url %q uptime %q", s2.AppName(), s2.RepoLabel(), s2.OpenURL(), s2.Uptime())
	}
}

func TestLOParseErrorsAndActions(t *testing.T) {
	for name, body := range map[string]string{
		"empty servers": `{"schema_version":1,"servers":[]}`,
		"null servers":  `{"schema_version":1,"servers":null}`,
	} {
		got, err := ParseLOJSON([]byte(body))
		if err != nil || len(got) != 0 {
			t.Errorf("%s: %+v, %v", name, got, err)
		}
	}
	if _, err := ParseLOJSON([]byte("not json")); err == nil {
		t.Error("bad json: expected error")
	}
	if _, err := ParseLOJSON([]byte(`{"schema_version":2,"servers":[]}`)); err == nil {
		t.Error("wrong schema_version: expected error")
	}

	f := &fakeRunner{}
	lo := NewLO("lo", "", f.fn)
	if err := lo.Kill(context.Background(), 3000, false); err != nil {
		t.Fatal(err)
	}
	if err := lo.Kill(context.Background(), 3000, true); err != nil {
		t.Fatal(err)
	}
	if err := lo.KillPID(context.Background(), 48213, true); err != nil {
		t.Fatal(err)
	}
	if len(f.calls) != 3 ||
		strings.Join(f.calls[0].args, " ") != "kill 3000" ||
		strings.Join(f.calls[1].args, " ") != "kill 3000 -9" ||
		strings.Join(f.calls[2].args, " ") != "kill --pid 48213 -9" {
		t.Errorf("kill calls = %+v", f.calls)
	}

	failing := &fakeRunner{respond: func(dir, name string, args []string) (RunResult, error) {
		return RunResult{ExitCode: 1, Stderr: "boom"}, nil
	}}
	loFail := NewLO("lo", "", failing.fn)
	if _, err := loFail.List(context.Background()); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Errorf("List nonzero err = %v", err)
	}
	if err := loFail.Kill(context.Background(), 3000, false); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Errorf("Kill nonzero err = %v", err)
	}
	spawn := &fakeRunner{respond: func(dir, name string, args []string) (RunResult, error) {
		return RunResult{}, errors.New("executable file not found")
	}}
	if _, err := NewLO("lo", "", spawn.fn).List(context.Background()); err == nil {
		t.Error("List spawn failure: expected error")
	}
	if _, err := NewLO("", "", f.fn).List(context.Background()); err == nil {
		t.Error("List unconfigured: expected error")
	}
}
