package syscmd

import (
	"context"
	"fmt"

	"github.com/0froq/termcast/internal/executil"
)

// Step is one command invocation.
type Step struct {
	Name string
	Args []string
}

// Command is one built-in system command.
type Command struct {
	ID          string
	Title       string
	Description string
	Keywords    []string
	Destructive bool
	KeepOpen    bool
	Hint        string
	Steps       []Step
	Run         func(ctx context.Context, r executil.Runner) error
}

// Execute runs the command steps (or its dynamic Run) through r.
func (c Command) Execute(ctx context.Context, r executil.Runner) error {
	if r == nil {
		r = executil.OS()
	}
	var err error
	if c.Run != nil {
		err = c.Run(ctx, r)
	} else {
		for _, st := range c.Steps {
			if _, runErr := r.Run(ctx, st.Name, st.Args...); runErr != nil {
				err = runErr
				break
			}
		}
	}
	if err == nil {
		return nil
	}
	if c.Hint != "" {
		return fmt.Errorf("%s: %w (%s)", c.Title, err, c.Hint)
	}
	return fmt.Errorf("%s: %w", c.Title, err)
}
