package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"regexp"
	"runtime/debug"
	"strings"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/0froq/termcast/internal/config"
	"github.com/0froq/termcast/internal/daemon"
	"github.com/0froq/termcast/internal/doctor"
	"github.com/0froq/termcast/internal/launchd"
	"github.com/0froq/termcast/internal/paths"
	"github.com/0froq/termcast/internal/shell"
	"github.com/0froq/termcast/internal/store"
	"github.com/0froq/termcast/internal/tui"
	"github.com/0froq/termcast/internal/update"
)

var Version = "0.1.3"

var releaseTagVersion = regexp.MustCompile(`^v\d+\.\d+\.\d+$`)

// CurrentVersion returns the Go module release tag for go-installed binaries,
// falling back to the build-time Version variable for checkout builds.
func CurrentVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		v := strings.TrimSpace(info.Main.Version)
		if releaseTagVersion.MatchString(v) {
			return strings.TrimPrefix(v, "v")
		}
	}
	return strings.TrimPrefix(strings.TrimSpace(Version), "v")
}

type commandKind int

const (
	cmdTUI commandKind = iota
	cmdHelp
	cmdVersion
	cmdDaemon
	cmdDaemonInstall
	cmdDaemonUninstall
	cmdDaemonStatus
	cmdDoctor
	cmdShell
	cmdShellInstall
	cmdShellUninstall
	cmdShellStatus
	cmdUpdate
)

type parsed struct {
	kind       commandKind
	cwd        string
	configPath string
	inline     bool
}

// Options carries streams and test hooks for Run.
type Options struct {
	Stdout  io.Writer
	Stderr  io.Writer
	Now     func() time.Time
	Launchd *launchd.Manager
	Doctor  doctor.Options
	Shell   *shell.Manager
	Update  func(ctx context.Context) (update.Result, error)
}

func helpText() string {
	return `termcast ` + CurrentVersion() + `

Usage:
  termcast [--cwd <path>] [--config <file>] [--inline]
  termcast daemon [install|uninstall|status]
  termcast shell [install|uninstall|status]
  termcast doctor
  termcast update
  termcast --version
  termcast -h | --help

Commands:
  termcast                      Open the TUI launcher
  termcast daemon               Run the clipboard/app-index/rates daemon in the foreground
  termcast daemon install       Write the LaunchAgent plist and bootstrap it
  termcast daemon uninstall     Boot the LaunchAgent out and remove its plist
  termcast daemon status        Show whether the LaunchAgent is installed and loaded
  termcast shell install        Add the zsh, bash or fish integration for space-triggered inline termcast
  termcast shell uninstall      Remove the shell integration from its startup file
  termcast shell status         Show whether the shell integration is installed
  termcast doctor               Check config, store, daemon, launchd and terminal setup
  termcast update               Rebuild and install the latest release with go install

Flags:
  --cwd <path>        Initial working directory for oo and shell context
  --config <file>     Use another config.toml
  --inline            Draw the TUI inline below the cursor instead of full screen
  --version           Print the version
  -h, --help          Show this help
`
}

func parseArgs(args []string) (parsed, error) {
	p := parsed{kind: cmdTUI}
	daemonMode := false
	shellMode := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-h" || a == "--help":
			p.kind = cmdHelp
			return p, nil
		case a == "--version":
			p.kind = cmdVersion
			return p, nil
		case a == "--inline":
			p.inline = true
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
			case !daemonMode && p.kind == cmdTUI && a == "doctor":
				p.kind = cmdDoctor
			case !daemonMode && p.kind == cmdTUI && a == "update":
				p.kind = cmdUpdate
			case !daemonMode && !shellMode && p.kind == cmdTUI && a == "shell":
				shellMode = true
				p.kind = cmdShell
			case shellMode && p.kind == cmdShell && a == "install":
				p.kind = cmdShellInstall
			case shellMode && p.kind == cmdShell && a == "uninstall":
				p.kind = cmdShellUninstall
			case shellMode && p.kind == cmdShell && a == "status":
				p.kind = cmdShellStatus
			case shellMode && p.kind == cmdShell:
				return p, fmt.Errorf("unknown shell command %q", a)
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
	if p.inline && p.kind != cmdTUI {
		return p, errors.New("--inline requires the TUI")
	}
	if p.kind == cmdShell {
		return p, errors.New("shell requires install, uninstall or status")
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
		fmt.Fprintf(stdout, "termcast %s\n", CurrentVersion())
		return 0
	case cmdTUI:
		return runTUI(p, stdout, stderr, opts)
	case cmdDaemon:
		return runDaemon(p, stdout, stderr, opts)
	case cmdDaemonInstall, cmdDaemonUninstall, cmdDaemonStatus:
		return runDaemonManage(p, stdout, stderr, opts)
	case cmdDoctor:
		return runDoctor(p, stdout, stderr, opts)
	case cmdShellInstall, cmdShellUninstall, cmdShellStatus:
		return runShellManage(p, stdout, stderr, opts)
	case cmdUpdate:
		return runUpdate(stdout, stderr, opts)
	}
	return 0
}

func runUpdate(stdout, stderr io.Writer, opts Options) int {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	run := opts.Update
	if run == nil {
		run = func(ctx context.Context) (update.Result, error) {
			return update.Run(ctx, update.Options{CurrentVersion: CurrentVersion()})
		}
	}
	res, err := run(ctx)
	if err != nil {
		fmt.Fprintf(stderr, "termcast: update: %v\n", err)
		return 1
	}
	if !res.Updated {
		fmt.Fprintf(stdout, "termcast %s is up to date\n", res.CurrentVersion)
		return 0
	}
	fmt.Fprintf(stdout, "updated termcast %s -> %s at %s\n", res.CurrentVersion, res.LatestVersion, res.Path)
	return 0
}

func runDoctor(p parsed, stdout, _ io.Writer, opts Options) int {
	dopts := opts.Doctor
	if dopts.Version == "" {
		dopts.Version = CurrentVersion()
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
	model := tui.New(tui.Options{Config: cfg, Store: st, Cwd: p.cwd, Now: opts.Now, Inline: p.inline})
	defer model.Close()
	program := tea.NewProgram(model)
	_, runErr := program.Run()
	if p.inline {
		if height := model.RenderedHeight(); height > 1 {
			fmt.Fprintf(os.Stdout, "\x1b[%dA\x1b[J", height-1)
		}
	}
	if runErr != nil {
		fmt.Fprintf(stderr, "termcast: %v\n", runErr)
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

func runShellManage(p parsed, stdout, stderr io.Writer, opts Options) int {
	mgr := opts.Shell
	if mgr == nil {
		var err error
		mgr, err = shell.New(shell.Options{})
		if err != nil {
			fmt.Fprintf(stderr, "termcast: shell: %v\n", err)
			return 1
		}
	}
	switch p.kind {
	case cmdShellInstall:
		if err := mgr.Install(); err != nil {
			fmt.Fprintf(stderr, "termcast: shell install: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "installed %s shell integration in %s\n", mgr.ShellName(), mgr.RCPath())
		fmt.Fprintf(stdout, "Open a new shell or run: source %s\n", mgr.RCPath())
	case cmdShellUninstall:
		if err := mgr.Uninstall(); err != nil {
			fmt.Fprintf(stderr, "termcast: shell uninstall: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "removed %s shell integration from %s\n", mgr.ShellName(), mgr.RCPath())
	case cmdShellStatus:
		st, err := mgr.Status()
		if err != nil {
			fmt.Fprintf(stderr, "termcast: shell status: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "Shell: %s\nrc: %s\nsnippet: %s\ninstalled: %s\n", st.Shell, st.RCPath, st.SnippetPath, yesNo(st.Installed))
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
