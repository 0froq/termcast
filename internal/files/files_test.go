package files

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/0froq/termcast/internal/executil"
)

type call struct {
	name string
	args []string
}

type fakeRunner struct {
	calls   []call
	respond func(name string, args []string) ([]byte, error)
}

func (f *fakeRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	f.calls = append(f.calls, call{name, append([]string(nil), args...)})
	if f.respond != nil {
		return f.respond(name, args)
	}
	return nil, nil
}

func makeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSpotlightSearch(t *testing.T) {
	root := t.TempDir()
	p1 := filepath.Join(root, "demo.txt")
	makeFile(t, p1, "hello")
	p2 := filepath.Join(root, "other.md")
	makeFile(t, p2, "other")
	mtime := time.Date(2026, 12, 20, 8, 0, 0, 0, time.Local)
	if err := os.Chtimes(p1, mtime, mtime); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(root, "missing.txt")
	r := &fakeRunner{respond: func(name string, args []string) ([]byte, error) {
		return []byte(p1 + "\n" + p2 + "\n" + missing + "\n"), nil
	}}
	s := New(Options{Sources: []string{"spotlight"}, Limit: 10, Runner: r})
	got, err := s.Search(context.Background(), "demo")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.calls) != 1 || r.calls[0].name != "mdfind" || len(r.calls[0].args) != 1 || !strings.Contains(r.calls[0].args[0], "*d*e*m*o*") {
		t.Errorf("mdfind call = %+v", r.calls)
	}
	if len(got) != 1 || got[0].Path != p1 || got[0].Name != "demo.txt" || got[0].Size != 5 || got[0].IsDir {
		t.Fatalf("results = %+v", got)
	}
	if !got[0].ModTime.Equal(mtime) {
		t.Errorf("ModTime = %v, want %v", got[0].ModTime, mtime)
	}

	// Too-short query does not run the runner.
	if got, err := s.Search(context.Background(), "a"); err != nil || len(got) != 0 || len(r.calls) != 1 {
		t.Errorf("short query = %+v, %v; calls=%d", got, err, len(r.calls))
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.Search(ctx, "demo"); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled search err = %v, want context.Canceled", err)
	}
}

func TestScanSearch(t *testing.T) {
	root := t.TempDir()
	makeFile(t, filepath.Join(root, "docs", "project.txt"), "abc")
	makeFile(t, filepath.Join(root, "docs", "demo.txt"), "1234")
	makeFile(t, filepath.Join(root, "code", "demo.go"), "package main")
	makeFile(t, filepath.Join(root, "node_modules", "demo.js"), "skip")
	makeFile(t, filepath.Join(root, ".hidden", "demo.txt"), "skip")
	s := New(Options{Sources: []string{"scan"}, ScanDirs: []string{root}, Limit: 10, Runner: &fakeRunner{}})

	got, err := s.Search(context.Background(), "project")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Name != "project.txt" || got[0].Size != 3 {
		t.Fatalf("project results = %+v", got)
	}

	got, err = s.Search(context.Background(), "DEMO")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range got {
		names = append(names, f.Name)
	}
	sort.Strings(names)
	if strings.Join(names, ",") != "demo.go,demo.txt" {
		t.Fatalf("demo results = %v, want only docs/demo.txt and code/demo.go", names)
	}

	// Fuzzy subsequence queries must still find files.
	fuzzy := New(Options{Sources: []string{"scan"}, ScanDirs: []string{root}, Limit: 10, Runner: &fakeRunner{}})
	for query, want := range map[string]string{"prj": "project.txt", "dmgo": "demo.go"} {
		got, err := fuzzy.Search(context.Background(), query)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) == 0 || got[0].Name != want {
			t.Errorf("fuzzy search %q = %+v, want %q first", query, got, want)
		}
	}
}

func TestActionsAndFormatSize(t *testing.T) {
	r := &fakeRunner{}
	f := File{Path: "/tmp/a.txt", Name: "a.txt"}
	if err := Open(context.Background(), f, r); err != nil {
		t.Fatal(err)
	}
	if err := Reveal(context.Background(), f, r); err != nil {
		t.Fatal(err)
	}
	if len(r.calls) != 2 ||
		strings.Join(r.calls[0].args, " ") != "/tmp/a.txt" ||
		strings.Join(r.calls[1].args, " ") != "-R /tmp/a.txt" {
		t.Errorf("calls = %+v", r.calls)
	}
	if got := strings.Join(OpenWithArgs("/Applications/Code.app", "/tmp/a.txt"), " "); got != "-a /Applications/Code.app /tmp/a.txt" {
		t.Errorf("OpenWithArgs = %q", got)
	}

	cases := map[int64]string{
		0:       "0 B",
		512:     "512 B",
		1536:    "1.5 KB",
		1048576: "1.0 MB",
		1572864: "1.5 MB",
	}
	for bytes, want := range cases {
		if got := FormatSize(bytes); got != want {
			t.Errorf("FormatSize(%d) = %q, want %q", bytes, got, want)
		}
	}
}

func TestDebouncer(t *testing.T) {
	d := NewDebouncer()
	defer d.Cancel()
	var mu sync.Mutex
	var ran []string
	done := make(chan struct{}, 1)
	d.Schedule(30*time.Millisecond, func(ctx context.Context) {
		mu.Lock()
		ran = append(ran, "first")
		mu.Unlock()
	})
	d.Schedule(10*time.Millisecond, func(ctx context.Context) {
		mu.Lock()
		ran = append(ran, "second")
		mu.Unlock()
		done <- struct{}{}
	})
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("debounced function did not run")
	}
	time.Sleep(50 * time.Millisecond)
	mu.Lock()
	got := append([]string(nil), ran...)
	mu.Unlock()
	if len(got) != 1 || got[0] != "second" {
		t.Errorf("ran = %v, want only second", got)
	}

	cancelled := make(chan string, 1)
	d.Schedule(20*time.Millisecond, func(ctx context.Context) { cancelled <- "ran" })
	d.Cancel()
	select {
	case v := <-cancelled:
		t.Fatalf("canceled debounce ran: %s", v)
	case <-time.After(60 * time.Millisecond):
	}
}

func TestOptionsDefaultLimitAndNilRunner(t *testing.T) {
	s := New(Options{Sources: []string{"spotlight"}})
	if s.limit <= 0 {
		t.Errorf("default limit = %d, want > 0", s.limit)
	}
	_ = executil.Func(nil)
}
