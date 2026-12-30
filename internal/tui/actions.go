package tui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/0froq/termcast/internal/apps"
	"github.com/0froq/termcast/internal/clipboard"
	"github.com/0froq/termcast/internal/executil"
	"github.com/0froq/termcast/internal/files"
	"github.com/0froq/termcast/internal/ooresolve"
	"github.com/0froq/termcast/internal/rex"
	"github.com/0froq/termcast/internal/scripts"
	"github.com/0froq/termcast/internal/snippets"
	"github.com/0froq/termcast/internal/syscmd"
	"github.com/trimwork/oo/handler"
)

func simulatePaste() {
	if runtime.GOOS != "darwin" {
		return
	}
	script := "delay 0.25\ntell application \"System Events\" to keystroke \"v\" using command down"
	cmd := exec.Command("osascript", "-e", script)
	if err := cmd.Start(); err == nil && cmd.Process != nil {
		_ = cmd.Process.Release()
	}
}

func (m *Model) copyToClipboard(text string, paste bool) tea.Cmd {
	if m.pb != nil {
		if err := m.pb.WriteText(text); err != nil {
			m.setStatusErr(fmt.Errorf("Copy failed: %w", err))
			return nil
		}
	}
	if paste || m.cfg.Clipboard.PasteOnEnter {
		simulatePaste()
		return tea.Quit
	}
	m.setStatusInfo("Copied")
	return nil
}

func (m *Model) copyTextCmd(text string) tea.Cmd {
	return m.copyToClipboard(text, false)
}

func (m *Model) copyImageToClipboard(path string, paste bool) tea.Cmd {
	if err := clipboard.WriteImageFile(path); err != nil {
		m.setStatusErr(fmt.Errorf("Copy image failed: %w", err))
		return nil
	}
	if paste || m.cfg.Clipboard.PasteOnEnter {
		simulatePaste()
		return tea.Quit
	}
	m.setStatusInfo("Copied image")
	return nil
}

// hideAfterClipboardPick closes Rex's Quick Terminal after a clipboard pick
// and resets the launcher so the next show starts at the root prompt.
func (m *Model) hideAfterClipboardPick() tea.Cmd {
	runner := m.runner
	return func() tea.Msg {
		rex.HideQuickTerminal(context.Background(), runner)
		return actionDoneMsg{reset: true}
	}
}

const pasteKeystrokeScript = "delay 0.25\ntell application \"System Events\" to keystroke \"v\" using command down"

// pasteIntoFocusedInput writes the clipboard item to the pasteboard, hides
// Rex's Quick Terminal so the previous app regains focus, then sends Cmd+V so
// the item lands in its focused input field.
func (m *Model) pasteIntoFocusedInput(kind, text, imagePath string) tea.Cmd {
	if kind == "image" {
		if err := clipboard.WriteImageFile(imagePath); err != nil {
			m.setStatusErr(fmt.Errorf("Copy image failed: %w", err))
			return nil
		}
	} else if m.pb != nil {
		if err := m.pb.WriteText(text); err != nil {
			m.setStatusErr(fmt.Errorf("Copy failed: %w", err))
			return nil
		}
	}
	runner := m.runner
	return func() tea.Msg {
		ctx := context.Background()
		if rex.HideQuickTerminal(ctx, runner) {
			sendPasteKeystroke(ctx, runner)
			return actionDoneMsg{reset: true}
		}
		simulatePaste()
		return tea.Quit()
	}
}

func sendPasteKeystroke(ctx context.Context, runner executil.Runner) {
	if runtime.GOOS != "darwin" || runner == nil {
		return
	}
	_, _ = runner.Run(ctx, "osascript", "-e", pasteKeystrokeScript)
}

func quickLookCmd(path string) tea.Cmd {
	return func() tea.Msg {
		cmd := exec.Command("qlmanage", "-p", path)
		if err := cmd.Start(); err == nil && cmd.Process != nil {
			_ = cmd.Process.Release()
		}
		return nil
	}
}

func (m *Model) executeSelected() tea.Cmd {
	cand, ok := m.selectedCandidate()
	if !ok || len(cand.Actions) == 0 {
		return nil
	}
	return m.executeAction(cand.Key, cand.Actions[0])
}

func (m *Model) activateSelected() tea.Cmd {
	if m.actionMode {
		return m.executeActionModeSelected()
	}
	if m.mode == ModePin {
		return m.pinSelected()
	}
	return m.executeSelected()
}

func (m *Model) executeAction(key string, a Action) tea.Cmd {
	if a.Destructive {
		m.statusErr = ""
		m.statusInfo = ""
		title := a.Confirm
		if title == "" {
			title = a.Label
		}
		m.confirm = &confirmState{CandidateKey: key, Title: title, Action: a}
		return nil
	}
	return m.runActionNow(key, a)
}

func (m *Model) runActionNow(key string, a Action) tea.Cmd {
	m.statusErr = ""
	m.statusInfo = ""
	bumped := false
	if a.Track {
		m.bumpUsage(key)
		bumped = true
	}
	var cmd tea.Cmd
	if a.Run != nil {
		cmd = a.Run(m)
	}
	if bumped || a.Rerank {
		m.recomputeRankedKeeping(key)
	}
	return cmd
}

func (m *Model) openActionPanel() tea.Cmd {
	cand, ok := m.selectedCandidate()
	if !ok || len(cand.Actions) == 0 {
		return nil
	}
	actions := append([]Action(nil), cand.Actions...)
	label := "Pin to top"
	if m.favorites[cand.Key] {
		label = "Unpin from top"
	}
	actions = append(actions, Action{
		Label:  label,
		Rerank: true,
		Run: func(m *Model) tea.Cmd {
			m.toggleFavorite(cand.Key)
			return nil
		},
	})
	cand.Actions = actions
	m.actionPanel = true
	m.actionIndex = 0
	m.actionCand = cand
	m.actionInput = newInput("Filter actions…")
	m.actionInput.SetWidth(maxInt(16, minInt(44, inputTextWidth(m.width)-2)))
	return m.actionInput.Focus()
}

func (m *Model) startSnippet(s snippets.Snippet) tea.Cmd {
	labels := snippets.FindArgs(s.Content)
	if len(labels) == 0 {
		return m.copySnippetWithArgs(s, nil)
	}
	p := &promptState{
		Kind:    "snippet",
		Snippet: s,
		Labels:  labels,
		Values:  make([]string, len(labels)),
	}
	p.Input = newInput("Enter argument value…")
	p.Input.SetWidth(inputTextWidth(m.width))
	m.prompt = p
	return p.Input.Focus()
}

func (m *Model) copySnippetWithArgs(s snippets.Snippet, values []string) tea.Cmd {
	labels := snippets.FindArgs(s.Content)
	args := map[string]string{}
	for i, label := range labels {
		if i < len(values) {
			args[label] = values[i]
		}
	}
	clip := ""
	if m.pb != nil {
		if t, err := m.pb.ReadText(); err == nil {
			clip = t
		}
	}
	rendered, ok := snippets.Render(s.Content, snippets.RenderOptions{
		Now:       m.now(),
		Clipboard: clip,
		Args:      args,
	})
	if !ok {
		m.setStatusErr(errors.New("Snippet arguments are incomplete"))
		return nil
	}
	return m.copyTextCmd(rendered)
}

func (m *Model) startScript(s scripts.Script) tea.Cmd {
	if len(s.Arguments) == 0 {
		return m.executeScript(s, nil)
	}
	labels := make([]string, len(s.Arguments))
	for i, a := range s.Arguments {
		labels[i] = firstNonEmpty(a.Placeholder, fmt.Sprintf("Argument %d", i+1))
	}
	p := &promptState{
		Kind:   "script",
		Script: s,
		Labels: labels,
		Values: make([]string, len(labels)),
	}
	p.Input = newInput("Enter argument value…")
	p.Input.SetWidth(inputTextWidth(m.width))
	m.prompt = p
	return p.Input.Focus()
}

func (m *Model) executeScript(s scripts.Script, args []string) tea.Cmd {
	cwd := m.cwd
	script := s
	return func() tea.Msg {
		res := scripts.Execute(context.Background(), script, args, cwd, scripts.OSExec)
		return scriptDoneMsg{script: script, result: res}
	}
}

func asyncAction(quit, refreshLO, reset bool, info string, fn func(ctx context.Context) error) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		err := fn(ctx)
		return actionDoneMsg{err: err, info: info, quit: quit, refreshLO: refreshLO, reset: reset}
	}
}

func openWithHide(ctx context.Context, runner executil.Runner, fn func(context.Context) error) error {
	hideDone := make(chan struct{})
	go func() {
		defer close(hideDone)
		rex.HideQuickTerminal(ctx, runner)
	}()
	err := fn(ctx)
	<-hideDone
	return err
}

func (m *Model) runSysCommand(cmd syscmd.Command) tea.Cmd {
	runner := m.runner
	info := ""
	if cmd.KeepOpen {
		info = cmd.Title
	}
	return asyncAction(!cmd.KeepOpen, false, false, info, func(ctx context.Context) error {
		return cmd.Execute(ctx, runner)
	})
}

func (m *Model) runAppOpen(app apps.App) tea.Cmd {
	runner := m.runner
	return asyncAction(false, false, true, "", func(ctx context.Context) error {
		if app.BundleID == rex.BundleID {
			// Hiding the Quick Terminal restores the previously focused app, so
			// finish hiding before raising Rex's main window.
			rex.HideQuickTerminal(ctx, runner)
			return apps.Open(ctx, app, runner)
		}
		return openWithHide(ctx, runner, func(ctx context.Context) error {
			return apps.Open(ctx, app, runner)
		})
	})
}

func (m *Model) runAppReveal(app apps.App) tea.Cmd {
	runner := m.runner
	return asyncAction(false, false, true, "", func(ctx context.Context) error {
		return openWithHide(ctx, runner, func(ctx context.Context) error {
			return apps.Reveal(ctx, app, runner)
		})
	})
}

func (m *Model) runAppQuit(pid int, force bool) tea.Cmd {
	return asyncAction(false, false, false, "", func(ctx context.Context) error {
		return apps.Quit(pid, force)
	})
}

func (m *Model) runOOOpen(plan ooresolve.Plan) tea.Cmd {
	runner := m.runner
	return asyncAction(false, false, true, "", func(ctx context.Context) error {
		return openWithHide(ctx, runner, func(ctx context.Context) error {
			env := handler.Env{
				GOOS:     runtime.GOOS,
				Handlers: plan.Handlers,
				Getenv:   os.Getenv,
				Run: func(argv []string, stdin io.Reader, stdout, stderr io.Writer) error {
					if len(argv) == 0 {
						return errors.New("oo: empty command")
					}
					_, err := runner.Run(ctx, argv[0], argv[1:]...)
					return err
				},
			}
			return handler.Open(plan.Target, plan.Handler, env)
		})
	})
}

func (m *Model) openURLCommand(url string) tea.Cmd {
	runner := m.runner
	return asyncAction(false, false, true, "", func(ctx context.Context) error {
		return openWithHide(ctx, runner, func(ctx context.Context) error {
			_, err := runner.Run(ctx, "open", url)
			return err
		})
	})
}

func (m *Model) loKillCommand(pid, port int, force bool) tea.Cmd {
	client := m.loClient
	return asyncAction(false, true, false, fmt.Sprintf("Stopped :%d", port), func(ctx context.Context) error {
		return client.KillPID(ctx, pid, force)
	})
}

func (m *Model) runFileOpen(f files.File) tea.Cmd {
	runner := m.runner
	return asyncAction(false, false, true, "", func(ctx context.Context) error {
		return openWithHide(ctx, runner, func(ctx context.Context) error {
			return files.Open(ctx, f, runner)
		})
	})
}

func (m *Model) runFileReveal(f files.File) tea.Cmd {
	runner := m.runner
	return asyncAction(false, false, true, "", func(ctx context.Context) error {
		return openWithHide(ctx, runner, func(ctx context.Context) error {
			return files.Reveal(ctx, f, runner)
		})
	})
}

func (m *Model) openAppPicker(f files.File) tea.Cmd {
	ti := newInput("Search apps…")
	ti.SetWidth(inputTextWidth(m.width))
	p := &pickerState{File: f, Input: ti}
	m.picker = p
	m.updatePicker()
	return p.Input.Focus()
}

func (m *Model) runOpenFileWith(f files.File, app apps.App) tea.Cmd {
	m.bumpUsage("app:" + app.Path)
	runner := m.runner
	return asyncAction(false, false, true, "", func(ctx context.Context) error {
		return openWithHide(ctx, runner, func(ctx context.Context) error {
			_, err := runner.Run(ctx, "open", files.OpenWithArgs(app.Path, f.Path)...)
			return err
		})
	})
}
