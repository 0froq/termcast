package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/cvt"
	uv "github.com/charmbracelet/ultraviolet"

	"github.com/0froq/termcast/internal/config"
	"github.com/0froq/termcast/internal/store"
)

func newShellMouseTestModel(t *testing.T, altScreen bool) *Model {
	t.Helper()
	emu := cvt.NewSafeEmulator(20, 4)
	emu.SetScrollbackSize(100)
	for i := 0; i < 10; i++ {
		_, _ = emu.WriteString(fmt.Sprintf("line%d\r\n", i))
	}
	if altScreen {
		_, _ = emu.WriteString("\x1b[?1049h")
	}
	s := &shellSession{emu: emu, cols: 20, rows: 4}
	s.trackMouseModes()
	return &Model{
		mode:         ModeShell,
		width:        80,
		height:       24,
		cfg:          config.Default(),
		usage:        map[string]store.Usage{},
		favorites:    map[string]bool{},
		shellSession: s,
	}
}

func TestMouseModeEnabledForListsAndShell(t *testing.T) {
	m := newTestShellModel(t)
	if got := m.View().MouseMode; got != tea.MouseModeCellMotion {
		t.Fatalf("root list mouse mode = %v, want MouseModeCellMotion", got)
	}
	m.input.SetValue("> ")
	m.onInputChanged()
	if got := m.View().MouseMode; got != tea.MouseModeCellMotion {
		t.Fatalf("shell mouse mode = %v, want MouseModeCellMotion", got)
	}
	_, _ = m.Update(tea.KeyPressMsg{Code: ']', Mod: tea.ModCtrl})
	if got := m.View().MouseMode; got != tea.MouseModeCellMotion {
		t.Fatalf("mouse mode after leaving shell = %v, want root list mode", got)
	}
}

func TestShellMouseWheelScrollsHistory(t *testing.T) {
	m := newShellMouseTestModel(t, false)
	_, cmd := m.Update(tea.MouseWheelMsg{X: 10, Y: 8, Button: tea.MouseWheelUp})
	if cmd != nil {
		t.Fatalf("mouse wheel command = %T, want nil", cmd)
	}
	if m.shellScroll != shellWheelStep {
		t.Fatalf("shellScroll after wheel up = %d, want %d", m.shellScroll, shellWheelStep)
	}

	_, _ = m.Update(tea.MouseWheelMsg{X: 10, Y: 8, Button: tea.MouseWheelDown})
	if m.shellScroll != 0 {
		t.Fatalf("shellScroll after wheel down = %d, want 0", m.shellScroll)
	}

	for i := 0; i < 100; i++ {
		_, _ = m.Update(tea.MouseWheelMsg{X: 10, Y: 8, Button: tea.MouseWheelUp})
	}
	if max := m.shellSession.emu.ScrollbackLen(); m.shellScroll != max {
		t.Fatalf("shellScroll after many wheel ups = %d, want max %d", m.shellScroll, max)
	}
}

func TestShellMouseWheelSkipsHistoryInAltScreen(t *testing.T) {
	m := newShellMouseTestModel(t, true)
	_, _ = m.Update(tea.MouseWheelMsg{X: 10, Y: 8, Button: tea.MouseWheelUp})
	if m.shellScroll != 0 {
		t.Fatalf("shellScroll in alt screen = %d, want 0", m.shellScroll)
	}
}

func TestShellAltScreenWheelFallsBackToArrowKeys(t *testing.T) {
	for _, tc := range []struct {
		button tea.MouseButton
		want   string
	}{
		{tea.MouseWheelUp, "\x1b[A"},
		{tea.MouseWheelDown, "\x1b[B"},
	} {
		m := newShellMouseTestModel(t, true)
		got := make(chan string, 1)
		go func() {
			buf := make([]byte, 32)
			n, err := m.shellSession.emu.Read(buf)
			if err != nil {
				got <- ""
				return
			}
			got <- string(buf[:n])
		}()
		_, _ = m.Update(tea.MouseWheelMsg{X: 10, Y: 6, Button: tc.button})
		select {
		case b := <-got:
			if b != tc.want {
				t.Fatalf("wheel %v in alt screen = %q, want %q", tc.button, b, tc.want)
			}
		case <-time.After(time.Second):
			t.Fatalf("timed out waiting for alt-screen wheel %v key", tc.button)
		}
	}
}

func TestShellAltScreenWheelForwardsWhenMouseReportingEnabled(t *testing.T) {
	m := newShellMouseTestModel(t, true)
	_, _ = m.shellSession.emu.Write([]byte("\x1b[?1000h\x1b[?1006h"))
	if !m.shellSession.mouseReporting() {
		t.Fatal("mouse reporting not tracked after enabling mode")
	}
	got := make(chan string, 1)
	go func() {
		buf := make([]byte, 64)
		n, err := m.shellSession.emu.Read(buf)
		if err != nil {
			got <- ""
			return
		}
		got <- string(buf[:n])
	}()
	_, _ = m.Update(tea.MouseWheelMsg{X: 10, Y: 6, Button: tea.MouseWheelUp})
	select {
	case b := <-got:
		if b == "\x1b[A" || b == "" {
			t.Fatalf("wheel with mouse reporting = %q, want SGR wheel sequence", b)
		}
		if !strings.HasPrefix(b, "\x1b[<") {
			t.Fatalf("wheel with mouse reporting = %q, want SGR mouse sequence", b)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for forwarded wheel")
	}
	_, _ = m.shellSession.emu.Write([]byte("\x1b[?1000l"))
	if m.shellSession.mouseReporting() {
		t.Fatal("mouse reporting still enabled after resetting mode")
	}
}

func TestShellMouseEventTargetsEmulatorContent(t *testing.T) {
	if x, y := shellContentOrigin(); x != 2 || y != shellInputBoxHeight+1 {
		t.Fatalf("shellContentOrigin = %d,%d, want 2,%d", x, y, shellInputBoxHeight+1)
	}

	ev, ok := shellMouseEvent(tea.MouseClickMsg{X: 5, Y: 7, Button: tea.MouseLeft}, 2, 4, 20, 10)
	if !ok {
		t.Fatal("inside content mouse click was rejected")
	}
	click, ok := ev.(uv.MouseClickEvent)
	if !ok {
		t.Fatalf("event = %T, want uv.MouseClickEvent", ev)
	}
	if click.X != 3 || click.Y != 3 || click.Button != uv.MouseLeft {
		t.Fatalf("translated click = %+v, want (3,3) left", click.Mouse())
	}

	kinds := []struct {
		msg  tea.MouseMsg
		want string
	}{
		{tea.MouseReleaseMsg{X: 5, Y: 7, Button: tea.MouseLeft}, "uv.MouseReleaseEvent"},
		{tea.MouseWheelMsg{X: 5, Y: 7, Button: tea.MouseWheelUp}, "uv.MouseWheelEvent"},
		{tea.MouseMotionMsg{X: 5, Y: 7, Button: tea.MouseLeft}, "uv.MouseMotionEvent"},
	}
	for _, tc := range kinds {
		ev, ok := shellMouseEvent(tc.msg, 2, 4, 20, 10)
		if !ok {
			t.Fatalf("%T inside content was rejected", tc.msg)
		}
		if got := fmt.Sprintf("%T", ev); got != tc.want {
			t.Errorf("%T translated to %s, want %s", tc.msg, got, tc.want)
		}
	}

	for _, msg := range []tea.MouseMsg{
		tea.MouseClickMsg{X: 1, Y: 7, Button: tea.MouseLeft},
		tea.MouseClickMsg{X: 5, Y: 3, Button: tea.MouseLeft},
		tea.MouseClickMsg{X: 22, Y: 7, Button: tea.MouseLeft},
		tea.MouseClickMsg{X: 5, Y: 14, Button: tea.MouseLeft},
	} {
		if _, ok := shellMouseEvent(msg, 2, 4, 20, 10); ok {
			t.Errorf("%T outside content was accepted", msg)
		}
	}
}
