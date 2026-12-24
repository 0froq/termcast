package update

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	ModulePath  = "github.com/0froq/termcast"
	CommandPath = "github.com/0froq/termcast/cmd/termcast"
)

// CommandFunc runs a command and returns separately captured stdout and
// stderr. Tests inject a fake implementation.
type CommandFunc func(ctx context.Context, name string, args []string, env []string) (stdout []byte, stderr []byte, err error)

type Options struct {
	CurrentVersion string
	Executable     string
	GoCommand      string
	RunCommand     CommandFunc
}

type Result struct {
	CurrentVersion string
	LatestVersion  string
	Updated        bool
	Path           string
}

// Run checks the latest Go module version and installs it into the directory
// of the current executable with `go install`.
func Run(ctx context.Context, opts Options) (Result, error) {
	current := strings.TrimPrefix(strings.TrimSpace(opts.CurrentVersion), "v")
	res := Result{CurrentVersion: current}
	target, err := executablePath(opts.Executable)
	if err != nil {
		return res, err
	}
	goCmd := strings.TrimSpace(opts.GoCommand)
	if goCmd == "" {
		goCmd = "go"
	}
	run := opts.RunCommand
	if run == nil {
		run = runCommand
	}

	stdout, stderr, err := run(ctx, goCmd, []string{"list", "-m", "-f", "{{.Version}}", ModulePath + "@latest"}, []string{"GOWORK=off"})
	if err != nil {
		return res, fmt.Errorf("check latest version: %w%s", err, commandOutput(stderr, stdout))
	}
	latestTag := strings.TrimSpace(string(stdout))
	if latestTag == "" {
		return res, errors.New("check latest version: empty version")
	}
	latest := strings.TrimPrefix(latestTag, "v")
	res.LatestVersion = latest
	if !isNewerVersion(current, latest) {
		return res, nil
	}
	installVersion := latestTag
	if !strings.HasPrefix(installVersion, "v") {
		installVersion = "v" + installVersion
	}
	env := []string{
		"GOBIN=" + filepath.Dir(target),
		"CGO_ENABLED=1",
		"GOWORK=off",
	}
	installOut, installErr, err := run(ctx, goCmd, []string{"install", CommandPath + "@" + installVersion}, env)
	if err != nil {
		return res, fmt.Errorf("go install failed: %w%s", err, commandOutput(installErr, installOut))
	}
	if info, err := os.Stat(target); err != nil || info.Size() == 0 {
		if err == nil {
			err = errors.New("installed binary is empty")
		}
		return res, fmt.Errorf("installed binary missing at %s: %w", target, err)
	}
	res.Updated = true
	res.Path = target
	return res, nil
}

func runCommand(ctx context.Context, name string, args []string, env []string) ([]byte, []byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = os.TempDir()
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.Bytes(), stderr.Bytes(), err
}

func commandOutput(stderr, stdout []byte) string {
	detail := strings.TrimSpace(string(stderr))
	if detail == "" {
		detail = strings.TrimSpace(string(stdout))
	}
	if detail == "" {
		return ""
	}
	return ": " + detail
}

func executablePath(override string) (string, error) {
	path := strings.TrimSpace(override)
	if path == "" {
		var err error
		path, err = os.Executable()
		if err != nil {
			return "", fmt.Errorf("locate executable: %w", err)
		}
	}
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("locate executable: %w", err)
	}
	return abs, nil
}

func isNewerVersion(current, latest string) bool {
	if latest == "" {
		return false
	}
	if current == "" {
		return true
	}
	cur, okCur := parseVersion(current)
	lat, okLat := parseVersion(latest)
	if okCur && okLat {
		n := len(cur)
		if len(lat) > n {
			n = len(lat)
		}
		for i := 0; i < n; i++ {
			a, b := 0, 0
			if i < len(cur) {
				a = cur[i]
			}
			if i < len(lat) {
				b = lat[i]
			}
			if a != b {
				return b > a
			}
		}
		return false
	}
	return current != latest
}

func parseVersion(v string) ([]int, bool) {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	if v == "" {
		return nil, false
	}
	parts := strings.Split(v, ".")
	out := make([]int, 0, len(parts))
	for _, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil {
			return nil, false
		}
		out = append(out, n)
	}
	return out, true
}
