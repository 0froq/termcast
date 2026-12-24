package tui

import (
	"image/color"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"

	"github.com/0froq/termcast/internal/config"
)

func TestThemeSwitchUpdatesAllPaletteStyles(t *testing.T) {
	t.Cleanup(func() { setDarkBackground(true) })
	m := New(Options{Config: config.Default()})
	m.width, m.height = 90, 20
	m.input.SetValue("toggle")
	m.onInputChanged()

	setDarkBackground(true)
	dark := m.View().Content
	for _, want := range []string{
		"48;2;43;43;43",
		"38;2;58;58;58",
		"38;2;232;232;232",
		"38;2;255;255;255",
	} {
		if !strings.Contains(dark, want) {
			t.Fatalf("dark view missing %q", want)
		}
	}

	setDarkBackground(false)
	light := m.View().Content
	for _, want := range []string{
		"48;2;230;230;230",
		"38;2;200;200;200",
		"38;2;28;28;28",
		"38;2;0;0;0",
	} {
		if !strings.Contains(light, want) {
			t.Fatalf("light view missing %q", want)
		}
	}
	if strings.Contains(light, "48;2;43;43;43") {
		t.Fatal("light view still contains dark selection background")
	}
}

func TestBackgroundColorMessageSwitchesThemeAndClearsScreen(t *testing.T) {
	t.Cleanup(func() { setDarkBackground(true) })
	m := New(Options{Config: config.Default()})
	m.width, m.height = 90, 20
	m.input.SetValue("toggle")
	m.onInputChanged()
	setDarkBackground(true)

	_, cmd := m.Update(tea.BackgroundColorMsg{Color: color.RGBA{R: 237, G: 237, B: 235, A: 255}})
	if cmd == nil {
		t.Fatal("background color change should return a command")
	}
	if currentDark {
		t.Fatal("background color change should switch to light palette")
	}
	if !strings.Contains(m.View().Content, "48;2;230;230;230") {
		t.Fatal("view did not pick up the light palette")
	}
}

func TestColorSchemeEventsSwitchTheme(t *testing.T) {
	t.Cleanup(func() { setDarkBackground(true) })
	m := New(Options{Config: config.Default()})
	m.width, m.height = 90, 20
	setDarkBackground(true)

	_, cmd := m.Update(uv.LightColorSchemeEvent{})
	if cmd == nil || currentDark {
		t.Fatal("light color scheme event should switch to light palette and redraw")
	}

	_, cmd = m.Update(uv.DarkColorSchemeEvent{})
	if cmd == nil || !currentDark {
		t.Fatal("dark color scheme event should switch to dark palette and redraw")
	}
}
