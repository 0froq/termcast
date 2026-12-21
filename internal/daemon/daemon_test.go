package daemon

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/0froq/termcast/internal/apps"
	"github.com/0froq/termcast/internal/clipboard"
	"github.com/0froq/termcast/internal/config"
	"github.com/0froq/termcast/internal/rates"
	"github.com/0froq/termcast/internal/store"
)

type fakePB struct {
	mu   sync.Mutex
	snap clipboard.Snapshot
	text string
}

func (f *fakePB) Snapshot() (clipboard.Snapshot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.snap, nil
}
func (f *fakePB) ReadText() (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.text, nil
}
func (f *fakePB) ReadImagePNG() ([]byte, int, int, error) { return nil, 0, 0, nil }
func (f *fakePB) WriteText(text string) error             { return nil }
func (f *fakePB) set(text string) {
	f.mu.Lock()
	f.text = text
	f.mu.Unlock()
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

const ratesFixture = `{"base":"USD","rates":{"CNY":7.1,"JPY":150}}`

func TestSocketServerCommands(t *testing.T) {
	path := filepath.Join(t.TempDir(), "termcast.sock")
	srv := NewSocketServer(path, func(ctx context.Context, line string) string {
		switch strings.TrimSpace(line) {
		case "ping":
			return "pong"
		case "echo hi":
			return "ok hi"
		default:
			return "err unknown"
		}
	})
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	for line, want := range map[string]string{"ping": "pong", "echo hi": "ok hi", "nope": "err unknown"} {
		got, err := SendCommand(path, line, time.Second)
		if err != nil || got != want {
			t.Errorf("SendCommand(%q) = %q, %v; want %q", line, got, err, want)
		}
	}
	if err := srv.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := SendCommand(path, "ping", 100*time.Millisecond); err == nil {
		t.Error("SendCommand after Close should fail")
	}
}

func TestSocketStartsBeforeInitialScan(t *testing.T) {
	dir := t.TempDir()
	sockDir, err := os.MkdirTemp("/tmp", "tc-sock")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(sockDir) })
	socketPath := filepath.Join(sockDir, "termcast.sock")
	st, err := store.Open(filepath.Join(dir, "termcast.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	scanStarted := make(chan struct{})
	releaseScan := make(chan struct{})
	var once sync.Once
	release := func() { once.Do(func() { close(releaseScan) }) }
	t.Cleanup(release)
	scanApps := func() ([]apps.App, error) {
		select {
		case <-scanStarted:
		default:
			close(scanStarted)
		}
		<-releaseScan
		return nil, nil
	}

	d := New(Options{
		Config: config.Default(), Store: st, ImagesDir: filepath.Join(dir, "clipboard"), SocketPath: socketPath,
		Pasteboard: &fakePB{snap: clipboard.Snapshot{}},
		ScanApps:   scanApps,
		WatchApps: func(ctx context.Context, onChange func()) (func(), error) {
			return func() {}, nil
		},
		Rates: rates.Fetcher{Fetch: func(ctx context.Context, url string) ([]byte, error) {
			return []byte(ratesFixture), nil
		}},
		PollInterval: time.Hour, RatesInterval: time.Hour,
		Now:  func() time.Time { return time.Unix(1_700_000_000, 0) },
		Logf: func(format string, args ...any) {},
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- d.Run(ctx) }()

	select {
	case <-scanStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("initial app scan did not start")
	}

	deadline := time.Now().Add(time.Second)
	var lastErr error
	ready := false
	for time.Now().Before(deadline) {
		resp, err := SendCommand(socketPath, "ping", 100*time.Millisecond)
		if err == nil && resp == "pong" {
			ready = true
			break
		}
		lastErr = err
		time.Sleep(10 * time.Millisecond)
	}
	if !ready {
		release()
		cancel()
		t.Fatalf("socket was not ready during the initial scan: %v", lastErr)
	}
	release()
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("daemon did not stop")
	}
}

func TestDaemonRunIntegratesPollerSocketAppsRates(t *testing.T) {
	dir := t.TempDir()
	sockDir, err := os.MkdirTemp("/tmp", "tc-sock")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(sockDir) })
	socketPath := filepath.Join(sockDir, "termcast.sock")
	imagesDir := filepath.Join(dir, "clipboard")
	st, err := store.Open(filepath.Join(dir, "termcast.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	cfg := config.Default()
	cfg.Clipboard.MaxItems = 10
	cfg.Clipboard.MaxAgeDays = 30
	cfg.Clipboard.MaxImageCacheMB = 10

	pb := &fakePB{
		snap: clipboard.Snapshot{ChangeCount: 1, HasText: true, SourceApp: "Safari"},
		text: "hello",
	}

	var scanMu sync.Mutex
	scanCalls := 0
	scanApps := func() ([]apps.App, error) {
		scanMu.Lock()
		defer scanMu.Unlock()
		scanCalls++
		list := []apps.App{{Path: "/Applications/A.app", Name: "A", DisplayName: "App A", BundleID: "com.a", Names: []string{"A"}}}
		if scanCalls > 1 {
			list = append(list, apps.App{Path: "/Applications/B.app", Name: "B", DisplayName: "App B", BundleID: "com.b", Names: []string{"B"}})
		}
		return list, nil
	}

	triggerWatch := make(chan struct{})
	watchReady := make(chan struct{})
	watchApps := func(ctx context.Context, onChange func()) (func(), error) {
		close(watchReady)
		go func() {
			select {
			case <-triggerWatch:
				onChange()
			case <-ctx.Done():
			}
		}()
		return func() {}, nil
	}

	ratesSaved := make(chan struct{}, 1)
	fetcher := rates.Fetcher{
		Fetch: func(ctx context.Context, url string) ([]byte, error) {
			return []byte(ratesFixture), nil
		},
		Now: func() time.Time { return time.Unix(1_700_000_000, 0) },
		Save: func(r map[string]float64, at time.Time) error {
			if err := st.ReplaceRates(r, at); err != nil {
				return err
			}
			select {
			case ratesSaved <- struct{}{}:
			default:
			}
			return nil
		},
	}

	d := New(Options{
		Config: cfg, Store: st, ImagesDir: imagesDir, SocketPath: socketPath,
		Pasteboard: pb, ScanApps: scanApps, WatchApps: watchApps, Rates: fetcher,
		PollInterval: 5 * time.Millisecond, RatesInterval: time.Hour,
		Now:  func() time.Time { return time.Unix(1_700_000_000, 0) },
		Logf: func(format string, args ...any) {},
	})

	ctx, cancel := context.WithCancel(context.Background())
	runDone := make(chan error, 1)
	go func() { runDone <- d.Run(ctx) }()

	waitFor(t, "initial clipboard poll", func() bool {
		items, _ := st.ListClipboard("", 10)
		return len(items) == 1 && items[0].Text == "hello"
	})

	// Wait until the socket server is up; that means initial setup completed.
	waitFor(t, "socket server", func() bool {
		got, err := SendCommand(socketPath, "ping", 200*time.Millisecond)
		return err == nil && got == "pong"
	})

	<-watchReady
	waitFor(t, "initial app sync", func() bool {
		list, _ := st.ListApps()
		return len(list) == 1 && list[0].Name == "A"
	})
	triggerWatch <- struct{}{}
	waitFor(t, "apps refresh after watch trigger", func() bool {
		list, _ := st.ListApps()
		return len(list) == 2
	})

	select {
	case <-ratesSaved:
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for rates refresh")
	}
	ratesList, _ := st.ListRates()
	if len(ratesList) != 3 { // USD, CNY, JPY
		t.Errorf("stored rates = %+v", ratesList)
	}

	// changeCount is unchanged, so only the explicit record command adds this item.
	pb.set("recorded")
	if got, err := SendCommand(socketPath, "record", 2*time.Second); err != nil || got != "ok" {
		t.Fatalf("record command = %q, %v", got, err)
	}
	waitFor(t, "recorded item", func() bool {
		items, _ := st.ListClipboard("", 10)
		return len(items) == 2
	})
	if got, err := SendCommand(socketPath, "bogus", time.Second); err != nil || !strings.HasPrefix(got, "err ") {
		t.Errorf("unknown command = %q, %v", got, err)
	}

	cancel()
	select {
	case err := <-runDone:
		if err != nil && !errors.Is(err, context.Canceled) {
			t.Fatalf("Run returned %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("daemon Run did not stop on cancel")
	}
	if _, err := SendCommand(socketPath, "ping", 100*time.Millisecond); err == nil {
		t.Error("socket still reachable after daemon stop")
	}
}
