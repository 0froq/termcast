package rex

import (
	"context"
	"strings"
	"testing"

	"github.com/0froq/termcast/internal/executil"
)

func TestHideQuickTerminalOnlyRunsInsideRex(t *testing.T) {
	t.Setenv("TERM_PROGRAM", "ghostty")
	calls := 0
	r := executil.Func(func(ctx context.Context, name string, args ...string) ([]byte, error) {
		calls++
		return []byte("hidden\n"), nil
	})
	if HideQuickTerminal(context.Background(), r) {
		t.Fatal("HideQuickTerminal outside Rex = true, want false")
	}
	if calls != 0 {
		t.Fatalf("calls = %d, want 0 outside Rex", calls)
	}
}

func TestHideQuickTerminalTogglesRexQuickTerminal(t *testing.T) {
	t.Setenv("TERM_PROGRAM", "rex")
	var script string
	r := executil.Func(func(ctx context.Context, name string, args ...string) ([]byte, error) {
		if name == "osascript" {
			script = strings.Join(args, " ")
		}
		return []byte("hidden\n"), nil
	})
	if !HideQuickTerminal(context.Background(), r) {
		t.Fatal("HideQuickTerminal inside Rex = false, want true")
	}
	if !strings.Contains(script, `ends with " - quick-terminal"`) || !strings.Contains(script, `perform "client.quick_terminal.toggle"`) {
		t.Fatalf("script = %q, want quick terminal toggle", script)
	}
}

func TestShowMainWindowScript(t *testing.T) {
	var script string
	r := executil.Func(func(ctx context.Context, name string, args ...string) ([]byte, error) {
		script = strings.Join(args, " ")
		return []byte("shown\n"), nil
	})
	if !ShowMainWindow(context.Background(), r) {
		t.Fatal("ShowMainWindow = false, want true")
	}
	if !strings.Contains(script, "quick-terminal") || !strings.Contains(script, "activate") || !strings.Contains(script, "show targetSession") {
		t.Fatalf("script = %q, want main session show", script)
	}
}
