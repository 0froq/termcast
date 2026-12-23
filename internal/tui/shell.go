package tui

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
)

type shellDoneMsg struct {
	command string
	err     error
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

// shellArgs starts a login interactive shell so commands see the same aliases,
// functions, PATH and environment as the user's normal terminal.
func shellArgs(shell, command string) []string {
	if strings.EqualFold(filepath.Base(shell), "fish") {
		return []string{"-lic", command}
	}
	return []string{"-ilc", command}
}

func (m *Model) shellExecCmd(command string) *exec.Cmd {
	shell := m.shellPath()
	cmd := exec.Command(shell, shellArgs(shell, command)...)
	if m.cwd != "" {
		cmd.Dir = m.cwd
	}
	return cmd
}

func (m *Model) shellCandidates() []Candidate {
	command := strings.TrimSpace(m.query)
	if command == "" {
		return nil
	}
	shell := m.shellPath()
	var preview strings.Builder
	fmt.Fprintf(&preview, "$ %s\n\n", command)
	fmt.Fprintf(&preview, "Shell: %s %s\n", shell, strings.Join(shellArgs(shell, "<command>"), " "))
	if m.cwd != "" {
		fmt.Fprintf(&preview, "Dir: %s\n", m.cwd)
	}
	preview.WriteString("Enter runs the command in your terminal with your shell config and returns here when it exits.")
	return []Candidate{{
		Key:      "shell:" + command,
		Title:    command,
		Subtitle: "Shell command  ·  Enter to run",
		Preview:  preview.String(),
		Texts:    []string{command, "shell", "命令"},
		Keywords: []string{"shell", "terminal", "命令"},
		Weight:   1.0,
		Actions: []Action{{
			Label: "Run",
			Run:   func(m *Model) tea.Cmd { return m.runShellCommand(command) },
		}},
	}}
}

func (m *Model) runShellCommand(command string) tea.Cmd {
	command = strings.TrimSpace(command)
	if command == "" {
		return nil
	}
	cmd := m.shellExecCmd(command)
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		return shellDoneMsg{command: command, err: err}
	})
}

func (m *Model) handleShellDone(msg shellDoneMsg) (tea.Model, tea.Cmd) {
	if m.mode == ModeShell {
		m.input.SetValue("")
		m.query = ""
		m.selected = 0
		m.rebuildCandidates()
		m.recomputeRanked()
	}
	m.statusErr = ""
	m.statusInfo = ""
	if msg.err != nil {
		var exitErr *exec.ExitError
		if errors.As(msg.err, &exitErr) && exitErr.ExitCode() >= 0 {
			m.setStatusErr(fmt.Errorf("$ %s  ·  exit code %d", msg.command, exitErr.ExitCode()))
		} else {
			m.setStatusErr(fmt.Errorf("$ %s  ·  %v", msg.command, msg.err))
		}
		return m, nil
	}
	m.setStatusInfo("$ " + msg.command)
	return m, nil
}
