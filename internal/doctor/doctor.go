// Package doctor checks the local termcast installation and environment.
package doctor

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/0froq/termcast/internal/config"
	"github.com/0froq/termcast/internal/daemon"
	"github.com/0froq/termcast/internal/launchd"
	"github.com/0froq/termcast/internal/paths"
	"github.com/0froq/termcast/internal/store"
)

type Status int

const (
	OK Status = iota
	Warn
	Fail
)

type Check struct {
	Name   string
	Status Status
	Detail string
}

// Options carries environment and test hooks for Run.
type Options struct {
	Version       string
	ConfigPath    string
	LookPath      func(string) (string, error)
	PingDaemon    func(path string, timeout time.Duration) (string, error)
	LaunchdStatus func(ctx context.Context) (launchd.Status, error)
	Getenv        func(string) string
}

func Run(ctx context.Context, opts Options) []Check {
	if opts.LookPath == nil {
		opts.LookPath = exec.LookPath
	}
	if opts.PingDaemon == nil {
		opts.PingDaemon = func(path string, timeout time.Duration) (string, error) {
			return daemon.SendCommand(path, "ping", timeout)
		}
	}
	if opts.Getenv == nil {
		opts.Getenv = os.Getenv
	}
	if opts.LaunchdStatus == nil {
		opts.LaunchdStatus = func(ctx context.Context) (launchd.Status, error) {
			return launchd.New(launchd.Options{}).Status(ctx)
		}
	}

	checks := []Check{
		checkVersion(opts),
		checkConfig(opts),
		checkStore(),
		checkDaemon(opts),
		checkLaunchd(ctx, opts),
		checkCommands(opts),
		checkTerminal(opts),
	}
	return checks
}

func HasFailures(checks []Check) bool {
	for _, c := range checks {
		if c.Status == Fail {
			return true
		}
	}
	return false
}

func Format(checks []Check) string {
	var b strings.Builder
	version := ""
	for _, c := range checks {
		if c.Name == "version" {
			version = c.Detail
		}
	}
	if version != "" {
		fmt.Fprintf(&b, "termcast doctor %s\n\n", version)
	} else {
		b.WriteString("termcast doctor\n\n")
	}
	ok, warn, fail := 0, 0, 0
	for _, c := range checks {
		if c.Name == "version" {
			continue
		}
		mark := "✓"
		switch c.Status {
		case OK:
			ok++
		case Warn:
			warn++
			mark = "!"
		case Fail:
			fail++
			mark = "✗"
		}
		fmt.Fprintf(&b, "  %s %-10s %s\n", mark, c.Name, c.Detail)
	}
	fmt.Fprintf(&b, "\n%d ok, %d warnings, %d failures\n", ok, warn, fail)
	if fail == 0 && warn == 0 {
		b.WriteString("No issues found.\n")
	} else if fail == 0 {
		b.WriteString("No failures. Warnings are optional or can be fixed by starting the daemon.\n")
	} else {
		b.WriteString("Fix the failures above, then run termcast doctor again.\n")
	}
	return b.String()
}

func checkVersion(opts Options) Check {
	v := opts.Version
	if v == "" {
		v = "dev"
	}
	return Check{Name: "version", Status: OK, Detail: v}
}

func checkConfig(opts Options) Check {
	path := opts.ConfigPath
	if path == "" {
		p, err := paths.ConfigFile()
		if err != nil {
			return Check{Name: "config", Status: Fail, Detail: err.Error()}
		}
		path = p
	}
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		if _, err := config.Load(path); err != nil {
			return Check{Name: "config", Status: Fail, Detail: err.Error()}
		}
		return Check{Name: "config", Status: OK, Detail: "defaults (no config file)"}
	}
	if _, err := config.Load(path); err != nil {
		return Check{Name: "config", Status: Fail, Detail: err.Error()}
	}
	return Check{Name: "config", Status: OK, Detail: path}
}

func checkStore() Check {
	dbPath, err := paths.DBFile()
	if err != nil {
		return Check{Name: "store", Status: Fail, Detail: err.Error()}
	}
	if _, err := os.Stat(dbPath); errors.Is(err, os.ErrNotExist) {
		return Check{Name: "store", Status: Warn, Detail: "database not created yet"}
	} else if err != nil {
		return Check{Name: "store", Status: Fail, Detail: err.Error()}
	}
	st, err := store.Open(dbPath)
	if err != nil {
		return Check{Name: "store", Status: Fail, Detail: err.Error()}
	}
	defer st.Close()
	apps, err := st.ListApps()
	if err != nil {
		return Check{Name: "store", Status: Fail, Detail: err.Error()}
	}
	clips, err := st.ListClipboard("", 0)
	if err != nil {
		return Check{Name: "store", Status: Fail, Detail: err.Error()}
	}
	detail := fmt.Sprintf("%d apps, %d clipboard items (%s)", len(apps), len(clips), dbPath)
	if len(apps) == 0 {
		return Check{Name: "store", Status: Warn, Detail: "app cache empty (" + dbPath + ")"}
	}
	return Check{Name: "store", Status: OK, Detail: detail}
}

func checkDaemon(opts Options) Check {
	socket := paths.SocketPath()
	resp, err := opts.PingDaemon(socket, 250*time.Millisecond)
	if err == nil && resp == "pong" {
		return Check{Name: "daemon", Status: OK, Detail: "online (" + socket + ")"}
	}
	return Check{Name: "daemon", Status: Warn, Detail: "offline (start with: termcast daemon install)"}
}

func checkLaunchd(ctx context.Context, opts Options) Check {
	st, err := opts.LaunchdStatus(ctx)
	if err != nil {
		return Check{Name: "launchd", Status: Warn, Detail: err.Error()}
	}
	switch {
	case st.Installed && st.Loaded:
		return Check{Name: "launchd", Status: OK, Detail: "LaunchAgent installed and loaded"}
	case st.Installed:
		return Check{Name: "launchd", Status: Warn, Detail: "installed but not loaded"}
	default:
		return Check{Name: "launchd", Status: Warn, Detail: "not installed (termcast daemon install)"}
	}
}

func checkCommands(opts Options) Check {
	required := []string{"open", "mdfind", "osascript", "qlmanage"}
	missing := []string{}
	for _, name := range required {
		if _, err := opts.LookPath(name); err != nil {
			missing = append(missing, name)
		}
	}
	optional := []string{}
	if _, err := opts.LookPath("blueutil"); err != nil {
		optional = append(optional, "blueutil")
	}
	if len(missing) > 0 {
		return Check{Name: "commands", Status: Warn, Detail: "missing: " + strings.Join(missing, ", ")}
	}
	detail := "open, mdfind, osascript, qlmanage available"
	if len(optional) > 0 {
		detail += "; optional missing: " + strings.Join(optional, ", ")
	}
	return Check{Name: "commands", Status: OK, Detail: detail}
}

func checkTerminal(opts Options) Check {
	term := opts.Getenv("TERM")
	if term == "" || term == "dumb" {
		return Check{Name: "terminal", Status: Warn, Detail: fmt.Sprintf("TERM=%q; interactive TUI needs a capable terminal", term)}
	}
	program := strings.TrimSpace(opts.Getenv("TERM_PROGRAM"))
	color := strings.TrimSpace(opts.Getenv("COLORTERM"))
	detail := "TERM=" + term
	if program != "" {
		detail = program + " (" + detail
		if color != "" {
			detail += ", " + color
		}
		detail += ")"
	} else if color != "" {
		detail += ", " + color
	}
	return Check{Name: "terminal", Status: OK, Detail: detail}
}
