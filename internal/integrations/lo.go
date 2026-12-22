package integrations

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type LoRepo struct {
	Name   string  `json:"name"`
	Owner  *string `json:"owner"`
	Root   string  `json:"root"`
	Subdir string  `json:"subdir"`
}

type LoWorktree struct {
	IsWorktree bool    `json:"is_worktree"`
	Name       *string `json:"name"`
	Path       *string `json:"path"`
}

// LoServer mirrors one record of the lo --json schema_version 1 contract.
type LoServer struct {
	Port          int         `json:"port"`
	Host          string      `json:"host"`
	Hosts         []string    `json:"hosts"`
	URL           string      `json:"url"`
	PID           int         `json:"pid"`
	Process       string      `json:"process"`
	Framework     *string     `json:"framework"`
	Cwd           *string     `json:"cwd"`
	Repo          *LoRepo     `json:"repo"`
	Branch        *string     `json:"branch"`
	Worktree      *LoWorktree `json:"worktree"`
	IsCurrent     bool        `json:"is_current"`
	UptimeSeconds *int64      `json:"uptime_seconds"`
	System        bool        `json:"system"`
}

type LoPayload struct {
	SchemaVersion int        `json:"schema_version"`
	GeneratedAt   string     `json:"generated_at"`
	Servers       []LoServer `json:"servers"`
}

// ParseLOJSON decodes and validates a lo --json payload.
func ParseLOJSON(data []byte) ([]LoServer, error) {
	var payload LoPayload
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, fmt.Errorf("lo json: %w", err)
	}
	if payload.SchemaVersion != 1 {
		return nil, fmt.Errorf("lo json: unsupported schema_version %d", payload.SchemaVersion)
	}
	if payload.Servers == nil {
		return []LoServer{}, nil
	}
	return payload.Servers, nil
}

// LO wraps the local lo CLI: lists servers via `lo --json` and kills via
// `lo kill <port>` or `lo kill --pid <pid>`.
type LO struct {
	Command string
	Dir     string
	Runner  RunFunc
}

func NewLO(command, dir string, runner RunFunc) *LO {
	if runner == nil {
		runner = OSRun
	}
	return &LO{Command: expandCommand(command), Dir: dir, Runner: runner}
}

func (l *LO) List(ctx context.Context) ([]LoServer, error) {
	if l == nil || l.Command == "" {
		return nil, fmt.Errorf("lo is not configured")
	}
	res, err := l.Runner(ctx, l.Dir, l.Command, "--json")
	if err != nil {
		return nil, err
	}
	if res.ExitCode != 0 {
		return nil, exitError("lo", res)
	}
	return ParseLOJSON([]byte(res.Stdout))
}

func (l *LO) Kill(ctx context.Context, port int, force bool) error {
	args := []string{"kill", strconv.Itoa(port)}
	if force {
		args = append(args, "-9")
	}
	return l.kill(ctx, args)
}

// KillPID stops only the selected process, which matters when two servers
// listen on the same port on different hosts.
func (l *LO) KillPID(ctx context.Context, pid int, force bool) error {
	args := []string{"kill", "--pid", strconv.Itoa(pid)}
	if force {
		args = append(args, "-9")
	}
	return l.kill(ctx, args)
}

func (l *LO) kill(ctx context.Context, args []string) error {
	if l == nil || l.Command == "" {
		return fmt.Errorf("lo is not configured")
	}
	res, err := l.Runner(ctx, l.Dir, l.Command, args...)
	if err != nil {
		return err
	}
	if res.ExitCode != 0 {
		return exitError("lo", res)
	}
	return nil
}

// HostLabel returns the listening host list, falling back to host.
func (s LoServer) HostLabel() string {
	if len(s.Hosts) > 0 {
		return strings.Join(s.Hosts, ", ")
	}
	return strings.TrimSpace(s.Host)
}

// AppName returns the framework when known, otherwise the process name.
func (s LoServer) AppName() string {
	if s.Framework != nil && strings.TrimSpace(*s.Framework) != "" {
		return *s.Framework
	}
	return s.Process
}

// RepoLabel mirrors the lo list formatting:
// `owner/repo (branch)`, `name [wt: name]`, or `-`.
func (s LoServer) RepoLabel() string {
	if s.Repo == nil {
		return "-"
	}
	name := s.Repo.Name
	if s.Worktree != nil && s.Worktree.IsWorktree {
		if s.Worktree.Name != nil && strings.TrimSpace(*s.Worktree.Name) != "" {
			return fmt.Sprintf("%s [wt: %s]", name, *s.Worktree.Name)
		}
		return name
	}
	base := name
	if s.Repo.Owner != nil && strings.TrimSpace(*s.Repo.Owner) != "" {
		base = *s.Repo.Owner + "/" + name
	}
	if s.Branch != nil && strings.TrimSpace(*s.Branch) != "" {
		return fmt.Sprintf("%s (%s)", base, *s.Branch)
	}
	return base
}

// OpenURL returns the record URL, falling back to http://localhost:<port>.
func (s LoServer) OpenURL() string {
	if strings.TrimSpace(s.URL) != "" {
		return s.URL
	}
	return fmt.Sprintf("http://localhost:%d", s.Port)
}

// Uptime renders uptime_seconds in the compact lo format (2h13m, 3d2h, ...).
func (s LoServer) Uptime() string {
	if s.UptimeSeconds == nil || *s.UptimeSeconds <= 0 {
		return ""
	}
	secs := *s.UptimeSeconds
	days := secs / 86400
	hours := (secs % 86400) / 3600
	mins := (secs % 3600) / 60
	switch {
	case days > 0:
		if hours > 0 {
			return fmt.Sprintf("%dd%dh", days, hours)
		}
		return fmt.Sprintf("%dd", days)
	case hours > 0:
		if mins > 0 {
			return fmt.Sprintf("%dh%dm", hours, mins)
		}
		return fmt.Sprintf("%dh", hours)
	case mins > 0:
		return fmt.Sprintf("%dm", mins)
	default:
		return fmt.Sprintf("%ds", secs)
	}
}
