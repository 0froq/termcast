package integrations

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"strings"

	"github.com/0froq/termcast/internal/paths"
)

// RunResult captures one command execution. ExitCode is the process exit
// status. Err is reserved for a command that could not be started or waited
// on.
type RunResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

// RunFunc executes a command in dir and captures stdout/stderr separately.
type RunFunc func(ctx context.Context, dir, name string, args ...string) (RunResult, error)

// OSRun is the production RunFunc.
func OSRun(ctx context.Context, dir, name string, args ...string) (RunResult, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	if dir != "" {
		cmd.Dir = dir
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	res := RunResult{Stdout: stdout.String(), Stderr: stderr.String()}
	if err == nil {
		return res, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		res.ExitCode = exitErr.ExitCode()
		return res, nil
	}
	res.ExitCode = -1
	return res, err
}

func expandCommand(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if strings.HasPrefix(raw, "~") {
		if expanded, err := paths.Expand(raw); err == nil {
			return expanded
		}
	}
	return raw
}

func exitError(name string, res RunResult) error {
	msg := strings.TrimSpace(res.Stderr)
	if msg != "" {
		return &ExitError{Name: name, Code: res.ExitCode, Message: msg}
	}
	return &ExitError{Name: name, Code: res.ExitCode}
}

// ExitError reports a command that exited with a non-zero status.
type ExitError struct {
	Name    string
	Code    int
	Message string
}

func (e *ExitError) Error() string {
	if e.Message != "" {
		return e.Name + ": " + e.Message
	}
	return e.Name + ": exit " + itoa(e.Code)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
