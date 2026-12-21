package integrations

import (
	"context"
	"errors"
	"strings"
)

// OO wraps the local oo CLI: previews via `oo --print <input>` and opens via
// `oo <input>` in Cwd.
type OO struct {
	Command string
	Cwd     string
	Runner  RunFunc
}

func NewOO(command, cwd string, runner RunFunc) *OO {
	if runner == nil {
		runner = OSRun
	}
	return &OO{Command: expandCommand(command), Cwd: cwd, Runner: runner}
}

// Resolve asks oo what input resolves to. ok is false when oo has no match or
// is not configured. A non-nil error means oo could not be run (for example
// the binary is missing), which callers treat as the integration being
// unavailable.
func (o *OO) Resolve(ctx context.Context, input string) (target string, ok bool, err error) {
	if o == nil || o.Command == "" || strings.TrimSpace(input) == "" {
		return "", false, nil
	}
	res, err := o.Runner(ctx, o.Cwd, o.Command, "--print", input)
	if err != nil {
		return "", false, err
	}
	if res.ExitCode != 0 {
		return "", false, nil
	}
	for _, line := range strings.Split(res.Stdout, "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			return trimmed, true, nil
		}
	}
	return "", false, nil
}

// Open runs `oo <input>` to perform the resolved action.
func (o *OO) Open(ctx context.Context, input string) error {
	if o == nil || o.Command == "" {
		return errors.New("oo is not configured")
	}
	input = strings.TrimSpace(input)
	if input == "" {
		return errors.New("oo: empty input")
	}
	res, err := o.Runner(ctx, o.Cwd, o.Command, input)
	if err != nil {
		return err
	}
	if res.ExitCode != 0 {
		return exitError("oo", res)
	}
	return nil
}
