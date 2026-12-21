package tui

import (
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
)

var (
	selectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true)
	dimStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	errStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	infoStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("78"))
	promptStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true)
)

func (m *Model) View() string {
	if m.width <= 0 {
		m.width = 80
	}
	if m.height <= 0 {
		m.height = 24
	}
	if m.output != nil && m.output.Kind == "fullOutput" {
		return m.viewFullOutput()
	}
	if m.output != nil {
		return m.viewInlineOutput()
	}
	if m.prompt != nil {
		return m.viewPrompt()
	}
	if m.picker != nil {
		return m.viewPicker()
	}

	lines := []string{m.input.View()}
	mainHeight := maxInt(3, m.height-2)
	switch {
	case m.confirm != nil:
		lines = append(lines, m.renderConfirm(mainHeight)...)
	case m.actionPanel:
		lines = append(lines, m.renderActionPanel(mainHeight)...)
	default:
		lines = append(lines, m.renderMain(mainHeight)...)
	}
	lines = append(lines, m.statusBar())
	return strings.Join(lines, "\n")
}

func (m *Model) renderMain(mainHeight int) []string {
	if m.width >= 100 {
		leftW := maxInt(32, m.width*55/100)
		rightW := maxInt(24, m.width-leftW-3)
		list := m.renderListLines(leftW, mainHeight)
		preview := m.renderPreview(rightW, mainHeight)
		rows := maxInt(len(list), len(preview))
		out := make([]string, 0, rows)
		for i := 0; i < rows; i++ {
			l, r := "", ""
			if i < len(list) {
				l = list[i]
			}
			if i < len(preview) {
				r = preview[i]
			}
			pad := leftW - lipgloss.Width(l)
			if pad < 0 {
				pad = 0
			}
			out = append(out, l+strings.Repeat(" ", pad)+" │ "+r)
		}
		return out
	}
	previewHeight := maxInt(3, mainHeight/2)
	listHeight := maxInt(1, mainHeight-previewHeight-1)
	out := m.renderListLines(m.width, listHeight)
	out = append(out, dimStyle.Render(strings.Repeat("─", maxInt(1, m.width))))
	preview := m.renderPreview(maxInt(10, m.width), previewHeight)
	out = append(out, preview...)
	return out
}

func (m *Model) renderListLines(width, maxRows int) []string {
	if len(m.results) == 0 {
		msgs := wrapText(strings.Join(m.emptyMessages(), "\n"), maxInt(10, width))
		for i, line := range msgs {
			msgs[i] = dimStyle.Render(line)
		}
		return msgs
	}
	window := maxInt(1, maxRows)
	if window > len(m.results) {
		window = len(m.results)
	}
	start := m.selected - window/2
	if start < 0 {
		start = 0
	}
	if start+window > len(m.results) {
		start = len(m.results) - window
		if start < 0 {
			start = 0
		}
	}
	end := minInt(len(m.results), start+window)
	lines := make([]string, 0, end-start)
	for i := start; i < end; i++ {
		c := m.results[i]
		text := c.Title
		if c.Subtitle != "" {
			text += "  " + c.Subtitle
		}
		text = truncateRunes(text, maxInt(6, width-2))
		if i == m.selected {
			lines = append(lines, selectedStyle.Render("▸ "+text))
		} else {
			lines = append(lines, "  "+text)
		}
	}
	return lines
}

func (m *Model) previewText() string {
	cand, ok := m.selectedCandidate()
	if !ok {
		return ""
	}
	return cand.Preview
}

func (m *Model) renderPreview(width, maxHeight int) []string {
	width = maxInt(10, width)
	maxHeight = maxInt(1, maxHeight)
	cand, ok := m.selectedCandidate()
	if !ok {
		return nil
	}
	if cand.ImagePath != "" {
		meta := wrapText(cand.Preview, width)
		if seq, ok := imagePreviewSequence(cand.ImagePath, maxInt(10, width-2), maxInt(4, minInt(20, maxHeight-2)), os.Getenv); ok {
			return clipHeight(append([]string{seq}, meta...), maxHeight)
		}
		return clipHeight(meta, maxHeight)
	}
	return clipHeight(wrapText(cand.Preview, width), maxHeight)
}

func (m *Model) emptyMessages() []string {
	switch m.mode {
	case ModeClipboard:
		if !m.daemonRunning {
			return []string{
				"剪贴板历史不可用：termcast daemon 未运行",
				"",
				"启用方法：",
				"  termcast daemon install   # 安装并启动 LaunchAgent",
				"  termcast daemon           # 或前台运行",
			}
		}
		if len(m.clipItems) == 0 {
			return []string{"剪贴板历史为空", "复制文本或图片后会出现在这里。"}
		}
		return []string{"没有匹配的剪贴板记录"}
	case ModeFiles:
		if m.fileErr != nil {
			return []string{"文件搜索失败: " + m.fileErr.Error()}
		}
		if len([]rune(strings.TrimSpace(m.input.Value()))) < 2 {
			return []string{"输入至少 2 个字符搜索文件"}
		}
		if m.fileSearching {
			return []string{"搜索中…"}
		}
		return []string{"没有匹配的文件"}
	case ModeEmoji:
		if m.emojiLib == nil {
			return []string{"emoji 词表加载失败"}
		}
		return []string{"输入关键词搜索 emoji", "例如：感动、tear、smile"}
	case ModeLO:
		if strings.TrimSpace(m.cfg.Integrations.LO) == "" {
			return []string{"未配置 lo 集成", `在 config.toml 的 [integrations] 设置 lo = "lo"`}
		}
		if m.loLoading {
			return []string{"正在读取 lo --json…"}
		}
		if m.loErr != nil {
			return []string{"lo 不可用: " + m.loErr.Error()}
		}
		if len(m.loServers) == 0 {
			return []string{"没有监听中的开发端口"}
		}
		return []string{"没有匹配的端口"}
	default:
		if m.query == "" {
			return []string{"没有候选项", "输入 clip / file / emoji / lo 加空格进入对应视图"}
		}
		return []string{"没有匹配结果"}
	}
}

func (m *Model) renderActionPanel(maxLines int) []string {
	lines := []string{promptStyle.Render("操作 · " + m.actionCand.Title), ""}
	for i, a := range m.actionCand.Actions {
		label := a.Label
		if a.Destructive {
			label += "（需确认）"
		}
		if i == m.actionIndex {
			lines = append(lines, selectedStyle.Render("▸ "+label))
		} else {
			lines = append(lines, "  "+label)
		}
	}
	return clipHeight(lines, maxLines)
}

func (m *Model) renderConfirm(maxLines int) []string {
	c := m.confirm
	lines := []string{
		promptStyle.Render("⚠ 确认操作"),
		"",
		"操作: " + c.Action.Label,
		"",
		"按 Enter 确认执行，Esc 取消。",
	}
	return clipHeight(lines, maxLines)
}

func (m *Model) viewPrompt() string {
	p := m.prompt
	title := "参数"
	if p.Kind == "snippet" {
		title = "Snippet · " + p.Snippet.Title
	} else {
		title = "脚本 · " + p.Script.Title
	}
	lines := []string{
		promptStyle.Render(title),
		dimStyle.Render(fmt.Sprintf("参数 %d/%d: %s", p.Index+1, len(p.Labels), p.Labels[p.Index])),
		"",
	}
	for i := 0; i < p.Index && i < len(p.Values); i++ {
		lines = append(lines, dimStyle.Render(p.Labels[i]+": ")+p.Values[i])
	}
	if p.Index > 0 {
		lines = append(lines, "")
	}
	lines = append(lines, p.Input.View(), "", dimStyle.Render("Enter 提交 · Esc 取消"))
	return strings.Join(lines, "\n")
}

func (m *Model) viewPicker() string {
	p := m.picker
	lines := []string{
		promptStyle.Render("用应用打开: " + p.File.Name),
		p.Input.View(),
		"",
	}
	if len(p.Apps) == 0 {
		lines = append(lines, dimStyle.Render("没有匹配的应用"))
	} else {
		window := 10
		start := p.Selected - window/2
		if start < 0 {
			start = 0
		}
		if start+window > len(p.Apps) {
			start = len(p.Apps) - window
			if start < 0 {
				start = 0
			}
		}
		end := minInt(len(p.Apps), start+window)
		for i := start; i < end; i++ {
			title := firstNonEmpty(p.Apps[i].DisplayName, p.Apps[i].Name)
			if i == p.Selected {
				lines = append(lines, selectedStyle.Render("▸ "+title))
			} else {
				lines = append(lines, "  "+title)
			}
		}
	}
	lines = append(lines, "", dimStyle.Render("↑↓ 选择 · Enter 打开 · Esc 取消"))
	return strings.Join(lines, "\n")
}

func (m *Model) viewInlineOutput() string {
	out := m.output
	lines := []string{promptStyle.Render("脚本结果 · " + out.Title), ""}
	summary := clipTextPreview(out.Text)
	if summary == "(空文本)" {
		summary = "(无输出)"
	}
	lines = append(lines, selectedStyle.Render("▸ "+truncateRunes(summary, maxInt(10, m.width-4))))
	lines = append(lines, "", out.Text)
	if out.Error != "" {
		lines = append(lines, "", errStyle.Render(out.Error))
	}
	lines = append(lines, "", dimStyle.Render("Enter 复制结果并退出 · Esc 返回"))
	wrapped := wrapText(strings.Join(lines, "\n"), maxInt(20, m.width))
	return strings.Join(clipHeight(wrapped, maxInt(5, m.height-1)), "\n")
}

func (m *Model) viewFullOutput() string {
	out := m.output
	header := "输出 · " + out.Title
	if out.Error != "" {
		header += "  " + out.Error
	}
	header = truncateRunes(header, maxInt(10, m.width))
	footer := truncateRunes("↑↓ / PgUp PgDn 滚动 · Enter 复制输出并退出 · Esc 返回", maxInt(10, m.width))
	return strings.Join([]string{promptStyle.Render(header), out.Viewport.View(), dimStyle.Render(footer)}, "\n")
}

func (m *Model) statusBar() string {
	mode := m.modeLabel()
	if m.mode == ModeClipboard {
		filter := "全部"
		switch m.clipboardKind {
		case "text":
			filter = "文本"
		case "image":
			filter = "图片"
		}
		mode += " · 筛选:" + filter
	}
	key := m.cfg.Keys.ActionPanel
	hints := fmt.Sprintf("↑↓ 选择 · Enter 执行 · %s 操作 · Esc 返回/退出", key)
	switch {
	case m.confirm != nil:
		hints = "Enter 确认 · Esc 取消"
	case m.actionPanel:
		hints = "↑↓ 选择操作 · Enter 执行 · Esc 关闭"
	case m.prompt != nil:
		hints = "Enter 提交 · Esc 取消"
	case m.picker != nil:
		hints = "↑↓ 选择应用 · Enter 打开 · Esc 取消"
	case m.output != nil:
		hints = "Enter 复制输出并退出 · Esc 返回"
	}
	plain := mode + "  ·  " + hints
	style := dimStyle
	if m.statusErr != "" {
		plain = "✗ " + m.statusErr + "  " + hints
		style = errStyle
	} else if m.statusInfo != "" {
		plain = "✓ " + m.statusInfo + "  " + hints
		style = infoStyle
	}
	return style.Render(truncateRunes(plain, maxInt(10, m.width)))
}

func wrapText(text string, width int) []string {
	if width < 1 {
		width = 1
	}
	var out []string
	for _, raw := range strings.Split(text, "\n") {
		if raw == "" {
			out = append(out, "")
			continue
		}
		runes := []rune(raw)
		for len(runes) > width {
			out = append(out, string(runes[:width]))
			runes = runes[width:]
		}
		out = append(out, string(runes))
	}
	return out
}

func clipHeight(lines []string, maxLines int) []string {
	if maxLines < 1 {
		maxLines = 1
	}
	if len(lines) > maxLines {
		return lines[:maxLines]
	}
	return lines
}

func truncateRunes(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if utf8.RuneCountInString(s) <= width {
		return s
	}
	runes := []rune(s)
	return string(runes[:width])
}
