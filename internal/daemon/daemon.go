package daemon

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/0froq/termcast/internal/apps"
	"github.com/0froq/termcast/internal/clipboard"
	"github.com/0froq/termcast/internal/config"
	"github.com/0froq/termcast/internal/executil"
	"github.com/0froq/termcast/internal/paths"
	"github.com/0froq/termcast/internal/rates"
	"github.com/0froq/termcast/internal/store"
)

// Options configure a Daemon. Zero values pick the production defaults; tests
// inject fake hooks for clipboard, app scan/watch and rate fetch.
type Options struct {
	Config        config.Config
	Store         *store.Store
	DBPath        string
	ImagesDir     string
	SocketPath    string
	Pasteboard    clipboard.Pasteboard
	Runner        executil.Runner
	ScanApps      func() ([]apps.App, error)
	Rates         rates.Fetcher
	WatchApps     func(ctx context.Context, onChange func()) (stop func(), err error)
	PollInterval  time.Duration
	RatesInterval time.Duration
	Now           func() time.Time
	Logf          func(format string, args ...any)
}

type Daemon struct {
	opts       Options
	store      *store.Store
	ownedStore bool
	poller     *clipboard.Poller
	logf       func(string, ...any)
}

func New(opts Options) *Daemon {
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Logf == nil {
		opts.Logf = func(string, ...any) {}
	}
	if opts.PollInterval <= 0 {
		opts.PollInterval = 400 * time.Millisecond
	}
	if opts.RatesInterval <= 0 {
		opts.RatesInterval = 6 * time.Hour
	}
	if opts.Pasteboard == nil {
		opts.Pasteboard = clipboard.Default()
	}
	if opts.ScanApps == nil {
		opts.ScanApps = apps.ScanDefault
	}
	if opts.ImagesDir == "" {
		opts.ImagesDir, _ = paths.ImagesDir()
	}
	if opts.SocketPath == "" {
		opts.SocketPath = paths.SocketPath()
	}
	if opts.Rates.URL == "" {
		opts.Rates.URL = rates.DefaultURL
	}
	if opts.Rates.Fetch == nil {
		opts.Rates.Fetch = rates.DefaultFetch
	}
	if opts.Rates.Now == nil {
		opts.Rates.Now = opts.Now
	}
	if opts.WatchApps == nil {
		opts.WatchApps = defaultWatchApps()
	}
	return &Daemon{opts: opts, logf: opts.Logf}
}

func defaultWatchApps() func(ctx context.Context, onChange func()) (func(), error) {
	return func(ctx context.Context, onChange func()) (func(), error) {
		var dirs []string
		for _, root := range apps.DefaultRoots {
			expanded, err := paths.Expand(root)
			if err != nil {
				continue
			}
			if info, err := os.Stat(expanded); err == nil && info.IsDir() {
				dirs = append(dirs, expanded)
			}
		}
		if len(dirs) == 0 {
			return func() {}, nil
		}
		return watchDirs(ctx, dirs, onChange)
	}
}

// Run runs the daemon until ctx is canceled. It returns nil on a clean
// shutdown.
func (d *Daemon) Run(ctx context.Context) error {
	if d.opts.Store != nil {
		d.store = d.opts.Store
	} else {
		dbPath := d.opts.DBPath
		if dbPath == "" {
			var err error
			dbPath, err = paths.DBFile()
			if err != nil {
				return err
			}
		}
		s, err := store.Open(dbPath)
		if err != nil {
			return fmt.Errorf("open store: %w", err)
		}
		d.store = s
		d.ownedStore = true
		defer func() { _ = s.Close() }()
	}
	if d.opts.Rates.Save == nil {
		st := d.store
		d.opts.Rates.Save = func(r map[string]float64, at time.Time) error {
			return st.ReplaceRates(r, at)
		}
	}
	d.poller = clipboard.NewPoller(clipboard.PollerOptions{
		Store:           d.store,
		Pasteboard:      d.opts.Pasteboard,
		ImagesDir:       d.opts.ImagesDir,
		IgnoreApps:      d.opts.Config.Clipboard.IgnoreApps,
		MaxItems:        d.opts.Config.Clipboard.MaxItems,
		MaxAgeDays:      d.opts.Config.Clipboard.MaxAgeDays,
		MaxImageCacheMB: d.opts.Config.Clipboard.MaxImageCacheMB,
		Now:             d.opts.Now,
	})

	// Start the socket before the initial scans so "ping" works immediately
	// while the daemon is still warming up.
	srv := NewSocketServer(d.opts.SocketPath, d.handleLine)
	if err := srv.Start(); err != nil {
		return fmt.Errorf("socket %s: %w", d.opts.SocketPath, err)
	}
	defer func() { _ = srv.Close() }()

	if err := d.refreshApps(ctx); err != nil {
		d.logf("app scan: %v", err)
	}
	pollCtx, cancelPoll := context.WithTimeout(ctx, 2*time.Second)
	if err := d.poller.PollOnce(pollCtx); err != nil && !errors.Is(err, context.Canceled) {
		d.logf("clipboard poll: %v", err)
	}
	cancelPoll()

	appRefresh := make(chan struct{}, 1)
	trigger := func() {
		select {
		case appRefresh <- struct{}{}:
		default:
		}
	}
	stopWatch, err := d.opts.WatchApps(ctx, trigger)
	if err != nil {
		d.logf("app watcher: %v", err)
	} else if stopWatch != nil {
		defer stopWatch()
	}

	go d.ratesLoop(ctx)

	ticker := time.NewTicker(d.opts.PollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			pc, cancel := context.WithTimeout(ctx, 2*time.Second)
			if err := d.poller.PollOnce(pc); err != nil && !errors.Is(err, context.Canceled) {
				d.logf("clipboard poll: %v", err)
			}
			cancel()
		case <-appRefresh:
			rc, cancel := context.WithTimeout(ctx, 20*time.Second)
			if err := d.refreshApps(rc); err != nil {
				d.logf("app scan: %v", err)
			}
			cancel()
		}
	}
}

func (d *Daemon) refreshApps(ctx context.Context) error {
	list, err := d.opts.ScanApps()
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return apps.SyncStore(d.store, list, d.opts.Now())
}

func (d *Daemon) ratesLoop(ctx context.Context) {
	refresh := func() {
		rc, cancel := context.WithTimeout(ctx, 20*time.Second)
		defer cancel()
		if _, _, err := d.opts.Rates.Refresh(rc); err != nil && !errors.Is(err, context.Canceled) {
			d.logf("rates refresh: %v", err)
		}
	}
	refresh()
	ticker := time.NewTicker(d.opts.RatesInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			refresh()
		}
	}
}

func (d *Daemon) handleLine(ctx context.Context, line string) string {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return "err empty command"
	}
	switch fields[0] {
	case "ping":
		return "pong"
	case "record":
		c, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		if err := d.poller.RecordNow(c); err != nil {
			return "err " + err.Error()
		}
		return "ok"
	case "refresh-apps":
		c, cancel := context.WithTimeout(ctx, 20*time.Second)
		defer cancel()
		if err := d.refreshApps(c); err != nil {
			return "err " + err.Error()
		}
		return "ok"
	default:
		return "err unknown command"
	}
}
