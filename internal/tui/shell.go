package tui

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/cvt"
	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/creack/pty"
	"golang.org/x/sys/unix"

	"github.com/0froq/termcast/internal/config"
)

const shellScrollbackLines = 10000

type shellSession struct {
	shell   string
	cmd     *exec.Cmd
	ptmx    *os.File
	emu     *cvt.SafeEmulator
	cols    int
	rows    int
	pending string
}

type shellOutputMsg struct {
	session *shellSession
	data    []byte
}

type shellExitMsg struct {
	session *shellSession
	waitErr error
}

func defaultShellPath() string {
	if shell := strings.TrimSpace(os.Getenv("SHELL")); shell != "" {
		return shell
	}
	return "zsh"
}

func (m *Model) shellPath() string {
	if shell := strings.TrimSpace(m.shell); shell != "" {
		return shell
	}
	return defaultShellPath()
}

func (m *Model) shellPrefix() string {
	prefix := m.cfg.Prefixes.Shell
	if prefix == "" {
		return config.Default().Prefixes.Shell
	}
	if strings.TrimSpace(prefix) == "" {
		return " "
	}
	return strings.ToLower(strings.TrimSpace(prefix))
}

func (m *Model) shellPrefixLabel() string {
	if m.shellPrefix() == " " {
		return "space"
	}
	return m.shellPrefix()
}

func (m *Model) quitKey() string {
	if key := strings.ToLower(strings.TrimSpace(m.cfg.Keys.Quit)); key != "" {
		return key
	}
	return config.Default().Keys.Quit
}

func (m *Model) shellReturnMessage() string {
	return "Shell kept running  ·  press space to resume"
}

// shellArgs starts an interactive login shell so the embedded session uses the
// same startup files, aliases, functions and prompt as the user's terminal.
func shellArgs(shell string) []string {
	return []string{"-il"}
}

const shellInputBoxHeight = 3

func (m *Model) shellSize() (width, height int) {
	w, h := m.viewSize()
	bodyH := maxInt(3, h-shellInputBoxHeight)
	return maxInt(10, w-4), maxInt(1, bodyH-2)
}

func (m *Model) startShellSession() (*shellSession, error) {
	width, height := m.shellSize()
	shell := m.shellPath()
	cmd := exec.Command(shell, shellArgs(shell)...)
	if m.cwd != "" {
		cmd.Dir = m.cwd
	}
	win := &pty.Winsize{Rows: uint16(height), Cols: uint16(width)}
	ptmx, err := pty.StartWithSize(cmd, win)
	if err != nil {
		return nil, err
	}
	emu := cvt.NewSafeEmulator(width, height)
	emu.SetScrollbackSize(shellScrollbackLines)
	s := &shellSession{
		shell: shell,
		cmd:   cmd,
		ptmx:  ptmx,
		emu:   emu,
		cols:  width,
		rows:  height,
	}
	// Terminal query replies and encoded keys written through the emulator's
	// input pipe are forwarded to the shell's PTY.
	go func() {
		_, _ = io.Copy(ptmx, emu)
	}()
	return s, nil
}

func (s *shellSession) Close() {
	if s == nil {
		return
	}
	if s.cmd != nil && s.cmd.Process != nil {
		_ = s.cmd.Process.Kill()
	}
	if s.ptmx != nil {
		_ = s.ptmx.Close()
	}
	if s.emu != nil {
		_ = s.emu.Close()
	}
}

// atShellPrompt reports whether the shell itself, rather than a foreground
// job such as less, vim or another interactive command, owns the terminal.
func (s *shellSession) atShellPrompt() bool {
	if s == nil || s.ptmx == nil || s.cmd == nil || s.cmd.Process == nil {
		return true
	}
	pgid, err := unix.IoctlGetInt(int(s.ptmx.Fd()), unix.TIOCGPGRP)
	if err != nil {
		return true
	}
	return pgid == s.cmd.Process.Pid
}

func readShellOutput(s *shellSession) tea.Cmd {
	return func() tea.Msg {
		buf := make([]byte, 32*1024)
		n, err := s.ptmx.Read(buf)
		if n > 0 {
			return shellOutputMsg{session: s, data: append([]byte(nil), buf[:n]...)}
		}
		waitErr := s.cmd.Wait()
		if waitErr == nil && err != nil && !errors.Is(err, io.EOF) {
			waitErr = err
		}
		return shellExitMsg{session: s, waitErr: waitErr}
	}
}

func (m *Model) resizeShellSession() {
	s := m.shellSession
	if s == nil {
		return
	}
	width, height := m.shellSize()
	if s.cols == width && s.rows == height {
		return
	}
	s.cols, s.rows = width, height
	s.emu.Resize(width, height)
	_ = pty.Setsize(s.ptmx, &pty.Winsize{Rows: uint16(height), Cols: uint16(width)})
}

// enterShellMode opens the persistent shell. An existing session keeps its
// cwd, environment and running programs. A non-empty initial command is typed
// into the shell after its first output.
func (m *Model) enterShellMode(initial string) tea.Cmd {
	m.input.SetValue("")
	m.query = ""
	m.selected = 0
	m.actionPanel = false
	m.pluginViewID = ""
	m.shellScroll = 0
	m.statusErr = ""
	m.statusInfo = ""
	initial = strings.TrimSpace(initial)

	if m.shellSession == nil {
		s, err := m.startShellSession()
		if err != nil {
			m.mode = ModeRoot
			m.setStatusErr(fmt.Errorf("Shell failed: %w", err))
			m.rebuildCandidates()
			m.recomputeRanked()
			return nil
		}
		m.shellSession = s
		if initial != "" {
			s.pending = initial
		}
		m.mode = ModeShell
		return readShellOutput(s)
	}

	m.mode = ModeShell
	m.resizeShellSession()
	if initial != "" && m.shellSession != nil {
		m.shellSession.emu.SendText(initial)
		m.shellSession.emu.SendKey(uv.KeyPressEvent{Code: uv.KeyEnter})
	}
	return nil
}

func (m *Model) resetShellWhenIdle() {
	if m.mode != ModeShell || m.shellSession == nil || !m.shellSession.atShellPrompt() {
		return
	}
	m.leaveShellMode()
	m.statusErr = ""
	m.statusInfo = ""
}

// leaveShellMode returns to the root launcher while keeping the shell alive.
func (m *Model) leaveShellMode() {
	m.shellScroll = 0
	m.mode = ModeRoot
	m.query = ""
	m.input.SetValue("")
	m.input.Placeholder = m.placeholderFor(ModeRoot)
	m.selected = 0
	m.rebuildCandidates()
	m.recomputeRanked()
}

func (m *Model) handleShellOutput(msg shellOutputMsg) (tea.Model, tea.Cmd) {
	if m.shellSession != msg.session {
		return m, nil
	}
	if msg.session.emu != nil && len(msg.data) > 0 {
		_, _ = msg.session.emu.Write(msg.data)
	}
	if msg.session.pending != "" && msg.session.emu != nil {
		initial := msg.session.pending
		msg.session.pending = ""
		msg.session.emu.SendText(initial)
		msg.session.emu.SendKey(uv.KeyPressEvent{Code: uv.KeyEnter})
	}
	return m, readShellOutput(msg.session)
}

func (m *Model) handleShellExit(msg shellExitMsg) (tea.Model, tea.Cmd) {
	if m.shellSession != msg.session {
		return m, nil
	}
	m.shellSession = nil
	if msg.session != nil {
		msg.session.Close()
	}
	if m.mode == ModeShell {
		m.leaveShellMode()
	}
	m.statusErr = ""
	m.statusInfo = ""
	if msg.waitErr != nil {
		var exitErr *exec.ExitError
		if errors.As(msg.waitErr, &exitErr) {
			m.setStatusErr(fmt.Errorf("Shell exited  ·  exit code %d", exitErr.ExitCode()))
		} else {
			m.setStatusErr(fmt.Errorf("Shell exited  ·  %v", msg.waitErr))
		}
	} else {
		m.setStatusInfo("Shell exited")
	}
	return m, nil
}

func (m *Model) handleShellKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if key == "ctrl+]" || key == "ctrl+5" {
		m.leaveShellMode()
		m.setStatusInfo(m.shellReturnMessage())
		return m, nil
	}
	s := m.shellSession
	if s == nil {
		m.leaveShellMode()
		return m, nil
	}
	atPrompt := s.atShellPrompt()
	if key == "esc" && atPrompt {
		m.leaveShellMode()
		m.setStatusInfo(m.shellReturnMessage())
		return m, nil
	}
	if !s.emu.IsAltScreen() {
		switch key {
		case "pgup":
			m.shellScroll = minInt(s.emu.ScrollbackLen(), m.shellScroll+maxInt(1, (s.rows)/2))
			return m, nil
		case "pgdown":
			m.shellScroll = maxInt(0, m.shellScroll-maxInt(1, (s.rows)/2))
			return m, nil
		}
	}
	if m.shellScroll > 0 {
		m.shellScroll = 0
	}
	s.emu.SendKey(uv.KeyPressEvent{
		Text:        msg.Text,
		Mod:         msg.Mod,
		Code:        msg.Code,
		ShiftedCode: msg.ShiftedCode,
		BaseCode:    msg.BaseCode,
		IsRepeat:    msg.IsRepeat,
	})
	return m, nil
}

func (m *Model) shellView(width, height int) string {
	s := m.shellSession
	innerW := maxInt(1, width-4)
	innerH := maxInt(1, height-2)
	content := s.emu.Render()
	if m.shellScroll > 0 && !s.emu.IsAltScreen() {
		content = renderShellScrollback(s.emu, innerW, innerH, m.shellScroll)
	} else if m.shellScroll == 0 && !s.emu.CursorHidden() {
		pos := s.emu.CursorPosition()
		if pos.X >= 0 && pos.X < innerW && pos.Y >= 0 && pos.Y < innerH {
			m.cursorX, m.cursorY = pos.X+2, pos.Y+1
			m.cursorOK = true
		}
	}
	lines := strings.Split(content, "\n")
	for len(lines) < innerH {
		lines = append(lines, "")
	}
	lines = lines[:innerH]
	border := borderStyle.Render("│")
	var out strings.Builder
	out.WriteString(m.shellTopBorder(width))
	for _, line := range lines {
		out.WriteString("\n" + border + " " + line + " " + border)
	}
	out.WriteString("\n" + m.shellBottomBorder(width))
	return out.String()
}

func shellTopBorder(width int, shell string) string {
	label := accentStyle.Render("termcast") + faintStyle.Render("  ·  shell  ·  ") + textStyle.Render(filepath.Base(shell))
	remaining := width - 5 - lipgloss.Width(label)
	if remaining < 0 {
		return borderStyle.Render("┌" + strings.Repeat("─", maxInt(0, width-2)) + "┐")
	}
	return borderStyle.Render("┌─ ") + label + borderStyle.Render(" "+strings.Repeat("─", remaining)+"┐")
}

func (m *Model) shellTopBorder(width int) string {
	return shellTopBorder(width, m.shellPath())
}

func (m *Model) shellBottomBorder(width int) string {
	inner := maxInt(1, width-6)
	return borderStyle.Render("└─ ") + m.statusLine(inner) + borderStyle.Render(" ─┘")
}

func renderShellScrollback(emu *cvt.SafeEmulator, width, height, offset int) string {
	sb := emu.Scrollback()
	maxOffset := sb.Len()
	if offset > maxOffset {
		offset = maxOffset
	}
	if offset < 0 {
		offset = 0
	}
	total := sb.Len() + height
	start := maxInt(0, total-height-offset)
	lines := make([]string, 0, height)
	for row := 0; row < height; row++ {
		index := start + row
		line := make(uv.Line, width)
		for x := 0; x < width; x++ {
			line[x] = uv.EmptyCell
		}
		if index < sb.Len() {
			src := sb.Line(index)
			for x := 0; x < minInt(width, len(src)); x++ {
				line[x] = src[x]
			}
		} else {
			screenRow := index - sb.Len()
			for x := 0; x < width; x++ {
				if cell := emu.CellAt(x, screenRow); cell != nil {
					line[x] = *cell
				}
			}
		}
		lines = append(lines, line.Render())
	}
	return strings.Join(lines, "\n")
}

func (m *Model) closeShell() {
	if m.shellSession != nil {
		m.shellSession.Close()
		m.shellSession = nil
	}
}
