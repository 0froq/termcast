package launchd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/0froq/termcast/internal/executil"
	"github.com/0froq/termcast/internal/paths"
)

type Options struct {
	PlistPath string
	LogPath   string
	ExecPath  string
	Runner    executil.Runner
	UID       int
}

type Manager struct {
	opts Options
}

type Status struct {
	Installed bool
	Loaded    bool
	PlistPath string
}

func New(opts Options) *Manager {
	if opts.PlistPath == "" {
		opts.PlistPath, _ = PlistPath()
	}
	if opts.LogPath == "" {
		opts.LogPath, _ = paths.LogFile()
	}
	if opts.ExecPath == "" {
		if p, err := os.Executable(); err == nil {
			opts.ExecPath = p
		}
	}
	if opts.Runner == nil {
		opts.Runner = executil.OS()
	}
	if opts.UID == 0 {
		opts.UID = os.Getuid()
	}
	return &Manager{opts: opts}
}

// PlistPath returns the plist path this manager manages.
func (m *Manager) PlistPath() string { return m.opts.PlistPath }

// LogPath returns the daemon log path this manager writes into the plist.
func (m *Manager) LogPath() string { return m.opts.LogPath }

func (m *Manager) serviceTarget() string {
	return fmt.Sprintf("gui/%d/%s", m.opts.UID, Label)
}

func (m *Manager) domain() string {
	return fmt.Sprintf("gui/%d", m.opts.UID)
}

// Install writes the LaunchAgent plist and bootstraps it through launchctl.
func (m *Manager) Install(ctx context.Context) error {
	if err := os.MkdirAll(filepath.Dir(m.opts.PlistPath), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(m.opts.LogPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(m.opts.PlistPath, []byte(PlistXML(m.opts.ExecPath, m.opts.LogPath)), 0o644); err != nil {
		return err
	}
	// The service may not be loaded yet, so bootout failure is expected.
	_, _ = m.opts.Runner.Run(ctx, "launchctl", "bootout", m.serviceTarget())
	if _, err := m.opts.Runner.Run(ctx, "launchctl", "bootstrap", m.domain(), m.opts.PlistPath); err != nil {
		return fmt.Errorf("launchctl bootstrap: %w", err)
	}
	return nil
}

// Uninstall boots the service out and removes its plist.
func (m *Manager) Uninstall(ctx context.Context) error {
	_, _ = m.opts.Runner.Run(ctx, "launchctl", "bootout", m.serviceTarget())
	if err := os.Remove(m.opts.PlistPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// Status reports whether the plist is installed and whether launchctl knows
// the service as loaded.
func (m *Manager) Status(ctx context.Context) (Status, error) {
	st := Status{PlistPath: m.opts.PlistPath}
	if _, err := os.Stat(m.opts.PlistPath); err == nil {
		st.Installed = true
	} else if !errors.Is(err, os.ErrNotExist) {
		return st, err
	}
	if _, err := m.opts.Runner.Run(ctx, "launchctl", "print", m.serviceTarget()); err == nil {
		st.Loaded = true
	}
	return st, nil
}
