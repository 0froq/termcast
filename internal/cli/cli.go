package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/0froq/termcast/internal/config"
	"github.com/0froq/termcast/internal/daemon"
	"github.com/0froq/termcast/internal/doctor"
	"github.com/0froq/termcast/internal/launchd"
	"github.com/0froq/termcast/internal/paths"
	"github.com/0froq/termcast/internal/store"
	"github.com/0froq/termcast/internal/tui"
	"github.com/0froq/termcast/internal/webterm"
)

var Version = "0.1.0"

type commandKind int

const (
	cmdTUI commandKind = iota
	cmdHelp
	cmdVersion
	cmdDaemon
	cmdDaemonInstall
	cmdDaemonUninstall
	cmdDaemonStatus
	cmdWeb
	cmdDoctor
)

type parsed struct {
	kind       commandKind
	cwd        string
	configPath string
	noOpen     bool
}

// Options carries streams and test hooks for Run.
type Options struct {
	Stdout  io.Writer
	Stderr  io.Writer
	Now     func() time.Time
	Launchd *launchd.Manager
	Web     webterm.Options
	Doctor  doctor.Options
}

func helpText() string {
	return `termcast ` + Version + `

Usage:
  termcast [--cwd <path>] [--config <file>]
  termcast daemon [install|uninstall|status]
  termcast web [--no-open]
  termcast doctor
  termcast --version
  termcast -h | --help

Commands:
  termcast                      Open the TUI launcher
  termcast daemon               Run the clipboard/app-index/rates daemon in the foreground
  termcast daemon install       Write the LaunchAgent plist and bootstrap it
  termcast daemon uninstall     Boot the LaunchAgent out and remove its plist
  termcast daemon status        Show whether the LaunchAgent is installed and loaded
  termcast web                  Run the TUI in a local browser terminal
  termcast doctor               Check config, store, daemon, launchd and terminal setup

Flags:
  --cwd <path>        Working directory passed from the quick-terminal recipe
  --config <file>     Use another config.toml
  --no-open           Do not open the browser for termcast web
  --version           Print the version
  -h, --help          Show this help
`
}

func parseArgs(args []string) (parsed, error) {
	p := parsed{kind: cmdTUI}
	daemonMode := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-h" || a == "--help":
			p.kind = cmdHelp
			return p, nil
		case a == "--version":
			p.kind = cmdVersion
			return p, nil
		case a == "--no-open":
			p.noOpen = true
		case a == "--cwd":
			i++
			if i >= len(args) {
				return p, errors.New("--cwd requires a path")
			}
			p.cwd = args[i]
		case strings.HasPrefix(a, "--cwd="):
			p.cwd = strings.TrimPrefix(a, "--cwd=")
			if p.cwd == "" {
				return p, errors.New("--cwd requires a path")
			}
		case a == "--config":
			i++
			if i >= len(args) {
				return p, errors.New("--config requires a file")
			}
			p.configPath = args[i]
		case strings.HasPrefix(a, "--config="):
			p.configPath = strings.TrimPrefix(a, "--config=")
			if p.configPath == "" {
				return p, errors.New("--config requires a file")
			}
		case strings.HasPrefix(a, "-"):
			return p, fmt.Errorf("unknown flag %q", a)
		default:
			switch {
			case !daemonMode && p.kind == cmdTUI && a == "help":
				p.kind = cmdHelp
				return p, nil
			case !daemonMode && p.kind == cmdTUI && a == "version":
				p.kind = cmdVersion
				return p, nil
			case !daemonMode && p.kind == cmdTUI && a == "daemon":
				daemonMode = true
				p.kind = cmdDaemon
			case !daemonMode && p.kind == cmdTUI && a == "web":
				p.kind = cmdWeb
			case !daemonMode && p.kind == cmdTUI && a == "doctor":
				p.kind = cmdDoctor
			case daemonMode && p.kind == cmdDaemon && a == "install":
				p.kind = cmdDaemonInstall
			case daemonMode && p.kind == cmdDaemon && a == "uninstall":
				p.kind = cmdDaemonUninstall
			case daemonMode && p.kind == cmdDaemon && a == "status":
				p.kind = cmdDaemonStatus
			case daemonMode && p.kind == cmdDaemon:
				return p, fmt.Errorf("unknown daemon command %q", a)
			default:
				return p, fmt.Errorf("unexpected argument %q", a)
			}
		}
	}
	if p.noOpen && p.kind != cmdWeb {
		return p, errors.New("--no-open requires web")
	}
	return p, nil
}

// Run executes the CLI and returns the process exit code.
func Run(args []string, opts Options) int {
	stdout := opts.Stdout
	if stdout == nil {
		stdout = os.Stdout
	}
	stderr := opts.Stderr
	if stderr == nil {
		stderr = os.Stderr
	}
	p, err := parseArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "termcast: %v\n\n%s", err, helpText())
		return 1
	}
	switch p.kind {
	case cmdHelp:
		fmt.Fprint(stdout, helpText())
		return 0
	case cmdVersion:
		fmt.Fprintf(stdout, "termcast %s\n", Version)
		return 0
	case cmdTUI:
		return runTUI(p, stdout, stderr, opts)
	case cmdDaemon:
		return runDaemon(p, stdout, stderr, opts)
	case cmdDaemonInstall, cmdDaemonUninstall, cmdDaemonStatus:
		return runDaemonManage(p, stdout, stderr, opts)
	case cmdWeb:
		return runWeb(p, stdout, stderr, opts)
	case cmdDoctor:
		return runDoctor(p, stdout, stderr, opts)
	}
	return 0
}

func runDoctor(p parsed, stdout, _ io.Writer, opts Options) int {
	dopts := opts.Doctor
	if dopts.Version == "" {
		dopts.Version = Version
	}
	if p.configPath != "" {
		dopts.ConfigPath = p.configPath
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	checks := doctor.Run(ctx, dopts)
	fmt.Fprint(stdout, doctor.Format(checks))
	if doctor.HasFailures(checks) {
		return 1
	}
	return 0
}

func runWeb(p parsed, stdout, stderr io.Writer, opts Options) int {
	wo := opts.Web
	if wo.Executable == "" {
		exe, err := os.Executable()
		if err != nil {
			fmt.Fprintf(stderr, "termcast: web: %v\n", err)
			return 1
		}
		wo.Executable = exe
	}
	if p.cwd != "" {
		wo.Cwd = p.cwd
	}
	if p.configPath != "" {
		if abs, err := filepath.Abs(p.configPath); err == nil {
			wo.ConfigPath = abs
		} else {
			wo.ConfigPath = p.configPath
		}
	}
	wo.NoOpen = wo.NoOpen || p.noOpen
	if wo.OnURL == nil {
		wo.OnURL = func(u string) {
			fmt.Fprintf(stdout, "termcast web: %s\n", u)
			fmt.Fprintln(stdout, "Press Ctrl+C to stop.")
		}
	}
	if wo.OnOpenError == nil {
		wo.OnOpenError = func(err error) {
			fmt.Fprintf(stderr, "termcast: could not open browser: %v\n", err)
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := webterm.Run(ctx, wo); err != nil {
		fmt.Fprintf(stderr, "termcast: web: %v\n", err)
		return 1
	}
	return 0
}

func runTUI(p parsed, _ io.Writer, stderr io.Writer, opts Options) int {
	cfg, err := config.Load(p.configPath)
	if err != nil {
		fmt.Fprintf(stderr, "termcast: %v\n", err)
		return 1
	}
	var st *store.Store
	if dbPath, err := paths.DBFile(); err == nil {
		if s, err := store.Open(dbPath); err == nil {
			st = s
			defer func() { _ = s.Close() }()
		} else {
			fmt.Fprintf(stderr, "termcast: store unavailable: %v\n", err)
		}
	}
	model := tui.New(tui.Options{Config: cfg, Store: st, Cwd: p.cwd, Now: opts.Now})
	program := tea.NewProgram(model)
	if _, err := program.Run(); err != nil {
		fmt.Fprintf(stderr, "termcast: %v\n", err)
		return 1
	}
	return 0
}

func runDaemon(p parsed, _ io.Writer, stderr io.Writer, opts Options) int {
	cfg, err := config.Load(p.configPath)
	if err != nil {
		fmt.Fprintf(stderr, "termcast: %v\n", err)
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	logf := func(format string, args ...any) {
		stamp := time.Now().Format("2006-01-02 15:04:05")
		fmt.Fprintf(stderr, "%s "+format+"\n", append([]any{stamp}, args...)...)
	}
	d := daemon.New(daemon.Options{Config: cfg, Logf: logf, Now: opts.Now})
	if err := d.Run(ctx); err != nil {
		fmt.Fprintf(stderr, "termcast: daemon: %v\n", err)
		return 1
	}
	return 0
}

func runDaemonManage(p parsed, stdout, stderr io.Writer, opts Options) int {
	mgr := opts.Launchd
	if mgr == nil {
		mgr = launchd.New(launchd.Options{})
	}
	ctx := context.Background()
	switch p.kind {
	case cmdDaemonInstall:
		if err := mgr.Install(ctx); err != nil {
			fmt.Fprintf(stderr, "termcast: daemon install: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "installed LaunchAgent %s\n", mgr.PlistPath())
	case cmdDaemonUninstall:
		if err := mgr.Uninstall(ctx); err != nil {
			fmt.Fprintf(stderr, "termcast: daemon uninstall: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "uninstalled LaunchAgent %s\n", mgr.PlistPath())
	case cmdDaemonStatus:
		st, err := mgr.Status(ctx)
		if err != nil {
			fmt.Fprintf(stderr, "termcast: daemon status: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "LaunchAgent: %s\ninstalled: %s\nloaded: %s\n", st.PlistPath, yesNo(st.Installed), yesNo(st.Loaded))
	}
	return 0
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}
