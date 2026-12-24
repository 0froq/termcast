package update

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type commandCall struct {
	name string
	args []string
	env  []string
}

func TestRunInstallsLatestWithGoInstall(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "termcast")
	if err := os.WriteFile(bin, []byte("old binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	wantPath, err := filepath.EvalSymlinks(bin)
	if err != nil {
		t.Fatal(err)
	}
	var calls []commandCall
	runner := func(ctx context.Context, name string, args []string, env []string) ([]byte, []byte, error) {
		calls = append(calls, commandCall{name: name, args: append([]string(nil), args...), env: append([]string(nil), env...)})
		if len(args) > 0 && args[0] == "list" {
			return []byte("v0.2.0\n"), nil, nil
		}
		if len(args) > 0 && args[0] == "install" {
			gobin := envValue(env, "GOBIN")
			if err := os.WriteFile(filepath.Join(gobin, "termcast"), []byte("new binary"), 0o755); err != nil {
				return nil, nil, err
			}
			return nil, nil, nil
		}
		return nil, nil, errors.New("unexpected command")
	}
	res, err := Run(context.Background(), Options{
		CurrentVersion: "0.1.0",
		Executable:     bin,
		RunCommand:     runner,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Updated || res.CurrentVersion != "0.1.0" || res.LatestVersion != "0.2.0" || res.Path != wantPath {
		t.Fatalf("result = %+v", res)
	}
	if len(calls) != 2 {
		t.Fatalf("calls = %+v, want list and install", calls)
	}
	if calls[0].name != "go" || strings.Join(calls[0].args, " ") != "list -m -f {{.Version}} github.com/0froq/termcast@latest" {
		t.Fatalf("list call = %+v", calls[0])
	}
	if got := envValue(calls[0].env, "GOWORK"); got != "off" {
		t.Fatalf("list GOWORK = %q, want off", got)
	}
	if calls[1].name != "go" || strings.Join(calls[1].args, " ") != "install github.com/0froq/termcast/cmd/termcast@v0.2.0" {
		t.Fatalf("install call = %+v", calls[1])
	}
	if got := envValue(calls[1].env, "GOBIN"); got != filepath.Dir(wantPath) {
		t.Fatalf("GOBIN = %q, want %q", got, filepath.Dir(wantPath))
	}
	if got := envValue(calls[1].env, "CGO_ENABLED"); got != "1" {
		t.Fatalf("CGO_ENABLED = %q, want 1", got)
	}
	got, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "new binary" {
		t.Fatalf("binary = %q, want new binary", got)
	}
}

func TestRunReportsUpToDateWithoutInstalling(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "termcast")
	if err := os.WriteFile(bin, []byte("old binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	calls := 0
	runner := func(ctx context.Context, name string, args []string, env []string) ([]byte, []byte, error) {
		calls++
		return []byte("v0.1.0\n"), nil, nil
	}
	res, err := Run(context.Background(), Options{CurrentVersion: "0.1.0", Executable: bin, RunCommand: runner})
	if err != nil {
		t.Fatal(err)
	}
	if res.Updated || res.LatestVersion != "0.1.0" || calls != 1 {
		t.Fatalf("result = %+v calls = %d, want up to date without install", res, calls)
	}
	got, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "old binary" {
		t.Fatalf("binary = %q, want unchanged", got)
	}
}

func TestRunReportsGoListFailure(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "termcast")
	if err := os.WriteFile(bin, []byte("old binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	calls := 0
	runner := func(ctx context.Context, name string, args []string, env []string) ([]byte, []byte, error) {
		calls++
		return nil, []byte("proxy unreachable"), errors.New("exit status 1")
	}
	_, err := Run(context.Background(), Options{CurrentVersion: "0.1.0", Executable: bin, RunCommand: runner})
	if err == nil || !strings.Contains(err.Error(), "proxy unreachable") {
		t.Fatalf("err = %v, want go list failure detail", err)
	}
	if calls != 1 {
		t.Fatalf("calls = %d, want only go list", calls)
	}
}

func TestRunReportsGoInstallFailureAndKeepsBinary(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "termcast")
	if err := os.WriteFile(bin, []byte("old binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	runner := func(ctx context.Context, name string, args []string, env []string) ([]byte, []byte, error) {
		if len(args) > 0 && args[0] == "list" {
			return []byte("v0.2.0\n"), nil, nil
		}
		return nil, []byte("compile failed"), errors.New("exit status 1")
	}
	_, err := Run(context.Background(), Options{CurrentVersion: "0.1.0", Executable: bin, RunCommand: runner})
	if err == nil || !strings.Contains(err.Error(), "compile failed") {
		t.Fatalf("err = %v, want go install failure detail", err)
	}
	got, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "old binary" {
		t.Fatalf("binary = %q, want unchanged", got)
	}
}

func envValue(env []string, key string) string {
	prefix := key + "="
	for _, entry := range env {
		if strings.HasPrefix(entry, prefix) {
			return strings.TrimPrefix(entry, prefix)
		}
	}
	return ""
}
