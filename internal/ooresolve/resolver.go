// Package ooresolve embeds the oo rule engine for termcast.
package ooresolve

import (
	"os"
	"strings"

	oocontext "github.com/trimwork/oo/context"
	"github.com/trimwork/oo/handler"
	"github.com/trimwork/oo/local"
	"github.com/trimwork/oo/rules"
)

// Plan is one resolved oo argument and the handler that opens it.
type Plan struct {
	Rule     string
	Target   rules.Target
	Handler  string
	Handlers rules.Handlers
	Display  string
}

// Resolver resolves arguments through oo's presets and user rules.
type Resolver struct {
	Cwd        string
	ConfigPath string
	Getenv     func(string) string
	Local      rules.LocalFinder
}

// Resolve returns the first oo rule matching input. ok is false when no rule
// matches; err reports an invalid rules file.
func (r *Resolver) Resolve(input string) (plan Plan, ok bool, err error) {
	input = strings.TrimSpace(input)
	if r == nil || input == "" {
		return Plan{}, false, nil
	}
	configPath := r.ConfigPath
	if configPath == "" {
		getenv := r.Getenv
		if getenv == nil {
			getenv = os.Getenv
		}
		configPath = rules.ConfigPath("", getenv)
	}
	cfg, err := rules.Load(configPath)
	if err != nil {
		return Plan{}, false, err
	}
	all := append(append([]rules.Rule{}, cfg.Rules...), rules.Presets()...)
	cwd := r.Cwd
	if cwd == "" {
		cwd = "."
	}
	ctx := oocontext.Detect(cwd)
	opt := rules.Options{Local: r.Local}
	if opt.Local == nil {
		opt.Local = &local.Client{Dir: cwd}
	}
	res, matched, _ := rules.Trace(input, ctx, all, opt)
	if !matched {
		return Plan{}, false, nil
	}
	handlerName := handler.Effective(res.Target, "")
	display := handler.PrintLine(res.Target)
	if display == "" && len(res.Target.Choices) > 0 {
		display = res.Target.Choices[0].URL
	}
	return Plan{
		Rule:     res.Rule.Name,
		Target:   res.Target,
		Handler:  handlerName,
		Handlers: cfg.Handlers,
		Display:  display,
	}, true, nil
}
