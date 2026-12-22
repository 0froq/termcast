package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/0froq/termcast/internal/clipboard"
	"github.com/0froq/termcast/internal/config"
)

type fakeShellPasteboard struct {
	written string
}

func (f *fakeShellPasteboard) Snapshot() (clipboard.Snapshot, error) {
	return clipboard.Snapshot{}, nil
}
func (f *fakeShellPasteboard) ReadText() (string, error) { return "", nil }
func (f *fakeShellPasteboard) ReadImagePNG() ([]byte, int, int, error) {
	return nil, 0, 0, clipboard.ErrNoImage
}
func (f *fakeShellPasteboard) WriteText(text string) error {
	f.written = text
	return nil
}

func shellTestOptions(pb clipboard.Pasteboard) Options {
	return Options{
		Config:     config.Default(),
		Pasteboard: pb,
		Now:        func() time.Time { return time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC) },
	}
}

func TestRenderShellSnapshotIsPlainAndClampsSelection(t *testing.T) {
	view := RenderShellSnapshot(shellTestOptions(&fakeShellPasteboard{}), ShellRequest{
		Query: "1+1", Width: 80, Height: 10, Selection: 99,
	})
	if strings.Contains(view.Content, "\x1b") {
		t.Fatalf("shell snapshot contains ANSI escapes: %q", view.Content)
	}
	if view.Count == 0 || view.Selection != view.Count-1 {
		t.Fatalf("selection = %d of %d, want clamped to last", view.Selection, view.Count)
	}
	if !strings.Contains(view.Content, "2") {
		t.Fatalf("snapshot missing calc result: %q", view.Content)
	}
}

func TestRunShellPrimaryCopiesResult(t *testing.T) {
	pb := &fakeShellPasteboard{}
	res := RunShellPrimary(shellTestOptions(pb), ShellRequest{Query: "1+1", Width: 80, Height: 10})
	if res.Err != nil || res.Interactive || res.Empty {
		t.Fatalf("result = %+v, want copied calc result", res)
	}
	if pb.written != "2" {
		t.Fatalf("clipboard wrote %q, want 2", pb.written)
	}
}

func TestRunShellPrimaryRequestsInteractiveConfirmation(t *testing.T) {
	res := RunShellPrimary(shellTestOptions(&fakeShellPasteboard{}), ShellRequest{
		Query: "empty trash", Width: 80, Height: 10,
	})
	if !res.Interactive {
		t.Fatalf("result = %+v, want interactive fallback for destructive command", res)
	}
}
