package tui

import (
	"fmt"
	"image/color"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// currentDark tracks the terminal background used by the active style set.
var currentDark = true

func setDarkBackground(dark bool) {
	currentDark = dark
	accent, text, muted, faint := "#000000", "#1C1C1C", "#686868", "#9E9E9E"
	border, selectBg := "#C8C8C8", "#E6E6E6"
	danger, success, warning, badgeInk := "#B91C1C", "#047857", "#B45309", "#FFFFFF"
	if dark {
		accent, text, muted, faint = "#FFFFFF", "#E8E8E8", "#9E9E9E", "#686868"
		border, selectBg = "#3A3A3A", "#2B2B2B"
		danger, success, warning, badgeInk = "#FF9B9B", "#8CE99A", "#FFD479", "#111111"
	}
	colAccent = lipgloss.Color(accent)
	colText = lipgloss.Color(text)
	colMuted = lipgloss.Color(muted)
	colFaint = lipgloss.Color(faint)
	colBorder = lipgloss.Color(border)
	colSelectBg = lipgloss.Color(selectBg)
	colDanger = lipgloss.Color(danger)
	colSuccess = lipgloss.Color(success)
	colWarning = lipgloss.Color(warning)
	colBadgeInk = lipgloss.Color(badgeInk)

	prefixBadgeStyle = lipgloss.NewStyle().Bold(true).Background(colAccent).Foreground(colBadgeInk)
	textStyle = lipgloss.NewStyle().Foreground(colText)
	dimStyle = lipgloss.NewStyle().Foreground(colMuted)
	faintStyle = lipgloss.NewStyle().Foreground(colFaint)
	accentStyle = lipgloss.NewStyle().Bold(true).Foreground(colAccent)
	tagStyle = lipgloss.NewStyle().Foreground(colAccent)
	rowTagStyle = lipgloss.NewStyle().Foreground(colText)
	runDotStyle = lipgloss.NewStyle().Bold(true).Foreground(colText)
	selectedTitleStyle = lipgloss.NewStyle().Bold(true).Foreground(colText)
	selectedMarkerStyle = lipgloss.NewStyle().Bold(true).Foreground(colAccent)
	previewKeyStyle = lipgloss.NewStyle().Foreground(colAccent)
	previewLabelStyle = lipgloss.NewStyle().Bold(true).Foreground(colAccent)
	infoStyle = lipgloss.NewStyle().Bold(true).Foreground(colSuccess)
	warnStyle = lipgloss.NewStyle().Bold(true).Foreground(colWarning)
	borderStyle = lipgloss.NewStyle().Foreground(colBorder)
	inputBoxStyle = lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(colBorder).Padding(0, 1)
	selectedInputStyle = lipgloss.NewStyle().Background(colSelectBg).Foreground(colText)
	outputBoxStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(colBorder).Padding(0, 1)
	cardStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(colAccent).Padding(1, 2)
	warnCardStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(colWarning).Padding(1, 2)
	selBgStyle = lipgloss.NewStyle().Background(colSelectBg)
	selRunDotStyle = lipgloss.NewStyle().Background(colSelectBg).Foreground(colAccent).Bold(true)
	selMarkerStyle = lipgloss.NewStyle().Background(colSelectBg).Foreground(colAccent).Bold(true)
	selTagStyle = lipgloss.NewStyle().Background(colSelectBg).Foreground(colAccent).Bold(true)
	selTitleStyle = lipgloss.NewStyle().Background(colSelectBg).Foreground(colAccent).Bold(true)
	selSubStyle = lipgloss.NewStyle().Background(colSelectBg).Foreground(colText)
}

// Palette: neutral ink and grayscale surfaces, one black/white accent, and
// semantic green/amber/red for status only. Everything is rebuilt for the
// active terminal background so colors update together on theme changes.
var (
	colAccent   color.Color
	colText     color.Color
	colMuted    color.Color
	colFaint    color.Color
	colBorder   color.Color
	colSelectBg color.Color
	colDanger   color.Color
	colSuccess  color.Color
	colWarning  color.Color
	colBadgeInk color.Color
)

var (
	prefixBadgeStyle    lipgloss.Style
	textStyle           lipgloss.Style
	dimStyle            lipgloss.Style
	faintStyle          lipgloss.Style
	accentStyle         lipgloss.Style
	tagStyle            lipgloss.Style
	rowTagStyle         lipgloss.Style
	runDotStyle         lipgloss.Style
	selectedTitleStyle  lipgloss.Style
	selectedMarkerStyle lipgloss.Style
	previewKeyStyle     lipgloss.Style
	previewLabelStyle   lipgloss.Style
	infoStyle           lipgloss.Style
	warnStyle           lipgloss.Style
	borderStyle         lipgloss.Style
	inputBoxStyle       lipgloss.Style
	selectedInputStyle  lipgloss.Style
	outputBoxStyle      lipgloss.Style
	cardStyle           lipgloss.Style
	warnCardStyle       lipgloss.Style
	selBgStyle          lipgloss.Style
	selRunDotStyle      lipgloss.Style
	selMarkerStyle      lipgloss.Style
	selTagStyle         lipgloss.Style
	selTitleStyle       lipgloss.Style
	selSubStyle         lipgloss.Style
)

func init() {
	setDarkBackground(true)
}

const inlineMaxHeight = 16

// selectionMarker leads the active row in lists, action panels and summaries.
const selectionMarker = "▍ "

// RenderedHeight returns the number of terminal rows drawn by the last view,
// so inline callers can clear the region after the program exits.
func (m *Model) RenderedHeight() int { return m.renderedHeight }

func (m *Model) viewSize() (int, int) {
	w, h := m.width, m.height
	if w <= 0 {
		w = 80
	}
	if h <= 0 {
		h = 24
	}
	if m.inline && h > inlineMaxHeight {
		h = inlineMaxHeight
	}
	return w, h
}

func (m *Model) View() tea.View {
	m.cursorOK = false
	content, images := m.viewContent()
	m.renderedHeight = 0
	if content != "" {
		m.renderedHeight = strings.Count(content, "\n") + 1
	}
	v := tea.NewView(content)
	v.AltScreen = !m.inline
	v.ReportFocus = true
	if (m.mode == ModeShell && m.shellSession != nil) || m.listMouseEnabled() {
		v.MouseMode = tea.MouseModeCellMotion
	}
	if !m.inline {
		v.WindowTitle = "termcast"
	}
	v.Images = images
	if m.cursorOK {
		shape := tea.CursorBar
		blink := true
		if m.mode == ModeShell && m.shellSession != nil {
			st, b := m.shellSession.emu.CursorStyle()
			shape = tea.CursorShape(st)
			blink = b
		}
		v.Cursor = &tea.Cursor{
			Position: tea.Position{X: m.cursorX, Y: m.cursorY},
			Shape:    shape,
			Blink:    blink,
		}
	}
	return v
}

func (m *Model) viewContent() (string, []tea.Image) {
	w, h := m.viewSize()
	m.width, m.height = w, h

	if m.mode == ModeShell && m.shellSession != nil {
		input := m.renderShellInput(w)
		inputH := lipgloss.Height(input)
		bodyH := maxInt(3, h-inputH)
		body := m.shellView(w, bodyH)
		if m.cursorOK {
			m.cursorY += inputH
		}
		content := input + "\n" + body
		images := m.shellImages(w, bodyH)
		if token := m.shellImageToken(); token != "" {
			lines := strings.Split(content, "\n")
			for i := range lines {
				lines[i] += token
			}
			content = strings.Join(lines, "\n")
		}
		return content, images
	}
	if m.output != nil && m.output.Kind == "fullOutput" {
		return m.viewFullOutput(), nil
	}
	if m.output != nil {
		return m.viewInlineOutput(), nil
	}
	if m.prompt != nil {
		return m.viewPrompt(), nil
	}
	if m.picker != nil {
		return m.viewPicker(), nil
	}

	input, inputCursorX, inputCursorY := m.renderInput(w, m.inline)
	var body []string
	var bodyImages []viewImage
	bodyCursorX, bodyCursorY := 0, 0
	bodyH := m.mainBodyHeight(input)
	switch {
	case m.confirm != nil:
		body = m.renderConfirm(w)
	case m.actionPanel:
		body, bodyCursorX, bodyCursorY = m.renderActionPanel(w)
	default:
		body, bodyImages = m.renderMain(bodyH)
	}
	if m.confirm != nil || m.actionPanel {
		if top := (bodyH - len(body)) / 2; top > 0 {
			body = append(make([]string, top), body...)
			bodyCursorY += top
		}
	}
	content := m.compose(input, body, m.statusBar())
	bodyTop := lipgloss.Height(input)
	if m.confirm == nil {
		m.cursorOK = true
		if m.actionPanel {
			m.cursorX, m.cursorY = bodyCursorX, bodyTop+bodyCursorY
		} else {
			m.cursorX, m.cursorY = inputCursorX, inputCursorY
		}
	}
	var images []tea.Image
	if m.imageSupportKnown {
		images = make([]tea.Image, 0, len(bodyImages))
		for _, im := range bodyImages {
			images = append(images, tea.Image{
				Image:  im.img,
				X:      im.x,
				Y:      im.y + bodyTop,
				Width:  im.width,
				Height: im.height,
			})
		}
	}
	return content, images
}

func (m *Model) mainBodyHeight(input string) int {
	_, h := m.viewSize()
	used := lipgloss.Height(input) + 1
	return maxInt(3, h-used)
}

// compose assembles a full-height screen: optional fixed top block, a body
// padded to fill the remaining rows, and a pinned status bar.
func (m *Model) compose(top string, body []string, status string) string {
	_, h := m.viewSize()
	var lines []string
	if top != "" {
		lines = append(lines, strings.Split(top, "\n")...)
	}
	bodyH := maxInt(1, h-len(lines)-1)
	lines = append(lines, fitHeight(body, bodyH)...)
	lines = append(lines, status)
	return strings.Join(lines, "\n")
}

func (m *Model) activePrefix() string {
	if m.actionMode {
		return strings.TrimSpace(m.actionOwner.Title) + "."
	}
	switch m.mode {
	case ModeApps:
		return strings.TrimSpace(m.cfg.Prefixes.Apps)
	case ModeSystem:
		return strings.TrimSpace(m.cfg.Prefixes.System)
	case ModeSnippets:
		return strings.TrimSpace(m.cfg.Prefixes.Snippets)
	case ModeScripts:
		return strings.TrimSpace(m.cfg.Prefixes.Scripts)
	case ModeClipboard:
		return strings.TrimSpace(m.cfg.Prefixes.Clipboard)
	case ModeFiles:
		return strings.TrimSpace(m.cfg.Prefixes.Files)
	case ModeEmoji:
		return strings.TrimSpace(m.cfg.Prefixes.Emoji)
	case ModeLO:
		return strings.TrimSpace(m.cfg.Prefixes.LO)
	case ModeShell:
		return ""
	case ModePin:
		return strings.TrimSpace(m.cfg.Prefixes.Pin)
	case ModePlugin:
		return strings.TrimSpace(m.pluginByID[m.pluginViewID].Prefix)
	default:
		return ""
	}
}

func (m *Model) renderInput(width int, plain bool) (string, int, int) {
	prefix := m.activePrefix()
	badge := ""
	offset := 0
	if prefix != "" {
		badge = prefixBadgeStyle.Render(" "+prefix+" ") + " "
		offset = lipgloss.Width(badge)
	}
	var view string
	var cursorCol int
	if m.inputSelected {
		view, cursorCol = renderSelectedInput(m.input)
	} else {
		view, cursorCol = renderTextInput(m.input)
	}
	content := badge + view
	if plain {
		return content, offset + cursorCol, 0
	}
	box := inputBoxStyle.Width(maxInt(10, width-2)).Render(content)
	return box, 2 + offset + cursorCol, 1
}

func (m *Model) renderInputBox(view string) string {
	w, _ := m.viewSize()
	return inputBoxStyle.Width(maxInt(10, w-2)).Render(view)
}

func (m *Model) renderShellInput(width int) string {
	text := truncateWidth("Shell active  ·  Esc returns", maxInt(8, width-4))
	return inputBoxStyle.Width(maxInt(10, width-2)).Render(dimStyle.Render(text))
}

// renderTextInput draws the input value and returns the column where the
// terminal cursor should be placed, relative to the rendered input start.
func renderTextInput(ti textinput.Model) (string, int) {
	width := ti.Width()
	if width < 4 {
		width = 40
	}
	value := ti.Value()
	if value == "" {
		placeholder := truncateWidth(ti.Placeholder, maxInt(1, width))
		return faintStyle.Render(placeholder), 0
	}
	runes := []rune(value)
	pos := ti.Position()
	if pos < 0 {
		pos = 0
	}
	if pos > len(runes) {
		pos = len(runes)
	}
	before := string(runes[:pos])
	after := string(runes[pos:])
	limit := maxInt(1, width)
	for before != "" && lipgloss.Width(before)+lipgloss.Width(after) > limit {
		r := []rune(before)
		before = string(r[1:])
	}
	if rem := limit - lipgloss.Width(before); lipgloss.Width(after) > rem {
		if rem <= 0 {
			after = ""
		} else {
			after = cutWidth(after, rem)
		}
	}
	return textStyle.Render(before) + textStyle.Render(after), lipgloss.Width(before)
}

// renderSelectedInput draws the whole input value highlighted with the cursor
// at the end, used when the launcher regains focus with an existing query.
func renderSelectedInput(ti textinput.Model) (string, int) {
	width := ti.Width()
	if width < 4 {
		width = 40
	}
	text := ti.Value()
	limit := maxInt(1, width)
	for text != "" && lipgloss.Width(text) > limit {
		runes := []rune(text)
		text = string(runes[1:])
	}
	if text == "" {
		return "", 0
	}
	return selectedInputStyle.Render(text), lipgloss.Width(text)
}

func cutWidth(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= width {
		return s
	}
	var b strings.Builder
	used := 0
	for _, r := range s {
		rw := lipgloss.Width(string(r))
		if used+rw > width {
			break
		}
		b.WriteRune(r)
		used += rw
	}
	return b.String()
}

func (m *Model) renderMain(height int) ([]string, []viewImage) {
	w, _ := m.viewSize()
	if w >= 96 {
		leftW := maxInt(34, w*57/100)
		if leftW > w-24 {
			leftW = maxInt(20, w-24)
		}
		rightW := maxInt(20, w-leftW-3)
		list := m.renderListLines(leftW, height)
		preview, pimg := m.renderPreview(rightW, height)
		rows := maxInt(len(list), len(preview))
		gutter := borderStyle.Render(" │ ")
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
			out = append(out, l+strings.Repeat(" ", pad)+gutter+r)
		}
		var images []viewImage
		if pimg != nil {
			im := *pimg
			im.x += leftW + 3
			images = append(images, im)
		}
		return out, images
	}

	previewH := maxInt(2, height*42/100)
	if previewH > height-2 {
		previewH = maxInt(1, height-2)
	}
	listH := maxInt(1, height-previewH-1)
	out := m.renderListLines(w, listH)
	out = append(out, borderStyle.Render(strings.Repeat("─", maxInt(1, w))))
	preview, pimg := m.renderPreview(w, previewH)
	out = append(out, preview...)
	var images []viewImage
	if pimg != nil {
		im := *pimg
		im.y += listH + 1
		images = append(images, im)
	}
	return fitHeight(out, height), images
}

func (m *Model) renderListLines(width, maxRows int) []string {
	if len(m.results) == 0 {
		return m.renderEmptyState(width, maxRows)
	}
	start, end := m.listWindowRows(maxRows)
	lines := make([]string, 0, end-start)
	for i := start; i < end; i++ {
		lines = append(lines, renderCandidateRow(m.results[i], width, i == m.selected, m.favorites[m.results[i].Key]))
	}
	return lines
}

func candidateTag(key string) string {
	switch {
	case strings.HasPrefix(key, "app:"):
		return "APP"
	case strings.HasPrefix(key, "sys:"):
		return "SYS"
	case strings.HasPrefix(key, "calc:"):
		return "CALC"
	case strings.HasPrefix(key, "currency:"):
		return "FX"
	case strings.HasPrefix(key, "unit:"):
		return "UNIT"
	case strings.HasPrefix(key, "time:"):
		return "TIME"
	case strings.HasPrefix(key, "oo"):
		return "OO"
	case strings.HasPrefix(key, "lo:"):
		return "LO"
	case strings.HasPrefix(key, "clip:"):
		return "CLIP"
	case strings.HasPrefix(key, "file:"):
		return "FILE"
	case strings.HasPrefix(key, "emoji:"):
		return "EMOJI"
	case strings.HasPrefix(key, "snippet:"):
		return "SNIP"
	case strings.HasPrefix(key, "script:"):
		return "RUN"
	case strings.HasPrefix(key, "prefix:"):
		return "VIEW"
	case strings.HasPrefix(key, "action:"):
		return "ACT"
	case strings.HasPrefix(key, "plugin:"):
		return "PLUG"
	default:
		return "ITEM"
	}
}

func candidatePrefix(selected bool) string {
	if selected {
		return selMarkerStyle.Render(selectionMarker)
	}
	return "  "
}

func renderCandidateRow(c Candidate, width int, selected bool, pinned bool) string {
	title := c.Title
	prefix := candidatePrefix(selected)
	if width < 30 {
		if pinned {
			title = "★ " + title
		}
		text := truncateWidth(title, maxInt(4, width-2))
		if selected {
			row := prefix + selTitleStyle.Render(text)
			if pad := width - 2 - lipgloss.Width(text); pad > 0 {
				row += selBgStyle.Render(strings.Repeat(" ", pad))
			}
			return row
		}
		return prefix + textStyle.Render(text)
	}

	tag := truncateWidth(candidateTag(c.Key), 5)
	inner := fmt.Sprintf("%-5s", tag)
	if pinned {
		inner = fmt.Sprintf("%-4s★", truncateWidth(tag, 4))
	}
	prefixW := 2
	suffixW := 1 + lipgloss.Width(inner) + 1
	avail := maxInt(10, width-prefixW-suffixW)
	titleMax := avail
	if avail >= 30 {
		titleMax = maxInt(6, avail*55/100)
	}
	title = truncateWidth(title, titleMax)
	sub := c.Subtitle
	subW := 0
	if sub != "" && avail >= 30 {
		subW = maxInt(10, avail-lipgloss.Width(title)-2)
		sub = truncateWidth(sub, subW)
		subW = lipgloss.Width(sub)
	}

	titleStyled := textStyle.Render(title)
	subStyle := dimStyle
	padStyle := lipgloss.NewStyle()
	suffix := " " + rowTagStyle.Render(inner) + " "
	if c.Running {
		suffix = " " + rowTagStyle.Render(inner) + runDotStyle.Render("●")
	}
	if selected {
		titleStyled = selTitleStyle.Render(title)
		subStyle = selSubStyle
		padStyle = selBgStyle
		dot := selBgStyle.Render(" ")
		if c.Running {
			dot = selRunDotStyle.Render("●")
		}
		suffix = selBgStyle.Render(" ") + selTagStyle.Render(inner) + dot
	}

	row := prefix + titleStyled
	if subW > 0 {
		gap := avail - lipgloss.Width(title) - subW
		if gap < 2 {
			gap = 2
		}
		row += padStyle.Render(strings.Repeat(" ", gap)) + subStyle.Render(sub)
	} else if pad := avail - lipgloss.Width(title); pad > 0 {
		row += padStyle.Render(strings.Repeat(" ", pad))
	}
	return row + suffix
}

func (m *Model) renderEmptyState(width, maxRows int) []string {
	msgs := m.emptyMessages()
	if len(msgs) == 0 {
		return nil
	}
	out := make([]string, 0, maxRows)
	for i, msg := range msgs {
		if msg == "" {
			out = append(out, "")
			continue
		}
		style := dimStyle
		if i == 0 {
			style = accentStyle
		} else if strings.HasPrefix(strings.TrimSpace(msg), "termcast") {
			style = tagStyle
		}
		for _, line := range wrapText(msg, maxInt(8, width-2)) {
			out = append(out, "  "+style.Render(line))
		}
	}
	return clipHeight(out, maxInt(1, maxRows))
}

func (m *Model) renderPreview(width, maxHeight int) ([]string, *viewImage) {
	width = maxInt(10, width)
	maxHeight = maxInt(1, maxHeight)
	cand, ok := m.selectedCandidate()
	if !ok {
		return m.renderGuide(width, maxHeight), nil
	}

	var lines []string
	contentH := maxHeight
	contentOrigin := 0
	if maxHeight >= 3 {
		head := previewLabelStyle.Render("PREVIEW") + faintStyle.Render("  ·  ") +
			selectedTitleStyle.Render(truncateWidth(cand.Title, maxInt(8, width-11)))
		lines = append(lines, head, borderStyle.Render(strings.Repeat("─", width)))
		contentH = maxHeight - 2
		contentOrigin = 2
	}
	if contentH <= 0 {
		return clipHeight(lines, maxHeight), nil
	}

	content := make([]string, 0, contentH)
	if cand.URL != "" && m.ogLoading[cand.URL] {
		content = append(content, dimStyle.Render("Loading OG image…"))
	}
	var placement *viewImage
	if cand.ImagePath != "" {
		if img := m.clipboardImage(cand.ImagePath); img != nil {
			cellW, cellH := m.cellSize()
			boxW := maxInt(10, width)
			boxH := imageRowsForWidth(img, boxW, cellW, cellH)
			maxBoxH := contentH - 1
			if maxBoxH < 1 {
				maxBoxH = contentH
			}
			if boxH > maxBoxH {
				boxH = maxBoxH
			}
			if boxH > 0 {
				imageY := contentOrigin + len(content)
				token := m.imageRowToken(cand, boxW, boxH)
				for i := 0; i < boxH; i++ {
					content = append(content, token)
				}
				placement = &viewImage{
					img: img, x: 0, y: imageY,
					width: boxW, height: boxH,
				}
				if len(content) < contentH {
					content = append(content, token)
				}
			}
		}
	} else if appPath, isApp := strings.CutPrefix(cand.Key, "app:"); isApp && appPath != "" {
		if img := m.appIcon(appPath); img != nil {
			cellW, cellH := m.cellSize()
			maxW := minInt(12, maxInt(4, width))
			maxH := maxInt(1, contentH-1)
			boxW, boxH := squareBox(maxW, maxH, cellW, cellH)
			if boxW > 0 && boxH > 0 {
				imageY := contentOrigin + len(content)
				token := m.imageRowToken(cand, boxW, boxH)
				for i := 0; i < boxH; i++ {
					content = append(content, token)
				}
				x := maxInt(0, (width-boxW)/2)
				placement = &viewImage{
					img: img, x: x, y: imageY,
					width: boxW, height: boxH,
				}
				if len(content) < contentH {
					content = append(content, token)
				}
			}
		}
	}
	remaining := contentH - len(content)
	if remaining > 0 {
		body := previewTextLines(cand.Preview, width)
		if len(body) > remaining {
			body = body[:remaining]
		}
		content = append(content, body...)
	} else if len(content) > contentH {
		content = content[:contentH]
	}
	lines = append(lines, content...)
	return clipHeight(lines, maxHeight), placement
}

type previewField struct {
	key   string
	value string
}

func previewTextLines(text string, width int) []string {
	raw := strings.Split(text, "\n")
	var out []string
	for i := 0; i < len(raw); {
		if key, value, ok := splitPreviewField(raw[i]); ok {
			fields := []previewField{{key: key, value: value}}
			j := i + 1
			for j < len(raw) {
				nextKey, nextValue, ok := splitPreviewField(raw[j])
				if !ok {
					break
				}
				fields = append(fields, previewField{key: nextKey, value: nextValue})
				j++
			}
			out = append(out, layoutPreviewFields(fields, width)...)
			i = j
			continue
		}
		for _, line := range wrapText(raw[i], width) {
			out = append(out, stylePreviewLine(line))
		}
		i++
	}
	return out
}

func splitPreviewField(line string) (string, string, bool) {
	idx := strings.Index(line, ": ")
	if idx <= 0 {
		return "", "", false
	}
	key := line[:idx]
	if !isPreviewKey(key) {
		return "", "", false
	}
	value := strings.TrimSpace(line[idx+2:])
	if value == "" {
		return "", "", false
	}
	return key, value, true
}

func layoutPreviewFields(fields []previewField, width int) []string {
	maxKey := 0
	for _, field := range fields {
		if w := lipgloss.Width(field.key); w > maxKey {
			maxKey = w
		}
	}
	valueCol := maxKey + 2
	if width-valueCol < 8 {
		var out []string
		for _, field := range fields {
			for _, line := range wrapText(field.key+": "+field.value, width) {
				out = append(out, stylePreviewLine(line))
			}
		}
		return out
	}
	var out []string
	for _, field := range fields {
		pad := maxKey - lipgloss.Width(field.key)
		prefix := strings.Repeat(" ", pad) + field.key + ": "
		wrapped := wrapText(field.value, width-valueCol)
		for i, part := range wrapped {
			if i == 0 {
				out = append(out, stylePreviewLine(prefix+part))
			} else {
				out = append(out, textStyle.Render(strings.Repeat(" ", valueCol)+part))
			}
		}
	}
	return out
}

func stylePreviewLine(line string) string {
	if strings.HasPrefix(line, "⚠") {
		return warnStyle.Render(line)
	}
	if idx := strings.Index(line, ": "); idx > 0 {
		key := line[:idx]
		if isPreviewKey(key) {
			return previewKeyStyle.Render(key+":") + textStyle.Render(line[idx+1:])
		}
	}
	return textStyle.Render(line)
}

func isPreviewKey(s string) bool {
	if len(s) == 0 || len(s) > 18 {
		return false
	}
	upper := false
	for _, r := range s {
		switch {
		case r >= 'A' && r <= 'Z':
			upper = true
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == ' ', r == '/', r == '&', r == '-':
		default:
			return false
		}
	}
	return upper
}

func (m *Model) renderGuide(width, maxHeight int) []string {
	lines := []string{
		previewLabelStyle.Render("QUICK GUIDE"),
		borderStyle.Render(strings.Repeat("─", width)),
	}
	for _, line := range wrapText("Type to search apps, commands, snippets, calculations and oo targets. Enter runs the selected item.", width) {
		lines = append(lines, textStyle.Render(line))
	}
	lines = append(lines, "")
	items := [][2]string{
		{"clip", "clipboard history"},
		{"file", "files"},
		{"emoji", "emoji"},
		{"lo", "local dev servers"},
		{"app", "applications only"},
		{"sys", "system commands only"},
		{"snip", "snippets only"},
		{"script", "script commands only"},
		{"pin", "pin entries"},
		{m.shellPrefixLabel(), "shell session"},
	}
	for _, item := range items {
		lines = append(lines, tagStyle.Render(fmt.Sprintf("%-6s", item[0]))+faintStyle.Render("  ")+dimStyle.Render(item[1]))
	}
	return clipHeight(lines, maxHeight)
}

func (m *Model) emptyMessages() []string {
	if m.actionMode {
		return []string{"No matching actions"}
	}
	switch m.mode {
	case ModeClipboard:
		if !m.daemonRunning {
			return []string{
				"Clipboard history is unavailable",
				"termcast daemon is not running.",
				"",
				"Start it with:",
				"  termcast daemon install   # install and start the LaunchAgent",
				"  termcast daemon           # or run it in the foreground",
			}
		}
		if len(m.clipItems) == 0 {
			return []string{"Clipboard history is empty", "Copy text or images and they will appear here."}
		}
		return []string{"No matching clipboard items"}
	case ModeFiles:
		if m.fileErr != nil {
			return []string{"File search failed: " + m.fileErr.Error()}
		}
		if len([]rune(strings.TrimSpace(m.input.Value()))) < 2 {
			return []string{"Type at least 2 characters to search files"}
		}
		if m.fileSearching {
			return []string{"Searching…"}
		}
		return []string{"No matching files"}
	case ModeEmoji:
		if m.emojiLib == nil {
			return []string{"Failed to load the emoji index"}
		}
		return []string{"Type a keyword to search emoji", "Try: tears, smile, wave"}
	case ModeLO:
		if strings.TrimSpace(m.cfg.Integrations.LO) == "" {
			return []string{"lo integration is not configured", `Set lo = "lo" under [integrations] in config.toml`}
		}
		if m.loLoading {
			return []string{"Reading lo --json…"}
		}
		if m.loErr != nil {
			return []string{"lo is unavailable: " + m.loErr.Error()}
		}
		if len(m.loServers) == 0 {
			return []string{"No listening dev servers"}
		}
		return []string{"No matching ports"}
	case ModePlugin:
		if m.pluginLoading {
			return []string{"Searching plugin…"}
		}
		if errText := m.pluginErrByID[m.pluginViewID]; errText != "" {
			return []string{"Plugin failed: " + errText}
		}
		return []string{"No matching plugin items"}
	case ModeShell:
		return []string{
			"Run a shell command",
			fmt.Sprintf("%s loads your normal shell config. Commands run in %s and termcast resumes when they exit.", m.shellPath(), m.cwd),
		}
	default:
		if m.query == "" {
			return []string{"Nothing selected", "Start typing, or enter clip / file / emoji / lo followed by a space."}
		}
		return []string{"No matching results"}
	}
}

func (m *Model) renderActionPanel(width int) ([]string, int, int) {
	maxW := minInt(width-4, 68)
	if maxW < 30 {
		maxW = maxInt(18, width-2)
	}
	innerW := maxInt(12, maxW-6)
	m.actionInput.SetWidth(maxInt(8, innerW-2))
	inputView, cursorCol := renderTextInput(m.actionInput)
	lines := []string{
		accentStyle.Render("ACTIONS") + faintStyle.Render("  ·  ") +
			selectedTitleStyle.Render(truncateWidth(m.actionCand.Title, maxInt(8, innerW-12))),
		"",
		inputView,
		"",
	}
	if w := lipgloss.Width(lines[0]); w < innerW {
		lines[0] += strings.Repeat(" ", innerW-w)
	}
	actions := m.filteredActions()
	if len(actions) == 0 {
		lines = append(lines, "  "+dimStyle.Render("No matching actions"))
	}
	for i, a := range actions {
		label := a.Label
		if a.Destructive {
			label += "  (confirm)"
		}
		label = truncateWidth(label, innerW-2)
		if i == m.actionIndex {
			lines = append(lines, selMarkerStyle.Render(selectionMarker)+selTitleStyle.Width(maxInt(8, innerW-2)).Render(label))
		} else {
			lines = append(lines, "  "+textStyle.Render(label))
		}
	}
	card := cardStyle.Render(strings.Join(lines, "\n"))
	cardLines := strings.Split(card, "\n")
	cardW := 0
	for _, line := range cardLines {
		if lw := lipgloss.Width(line); lw > cardW {
			cardW = lw
		}
	}
	left := maxInt(0, (width-cardW)/2)
	pad := strings.Repeat(" ", left)
	for i := range cardLines {
		cardLines[i] = pad + cardLines[i]
	}
	return cardLines, left + 3 + cursorCol, 4
}

func (m *Model) renderConfirm(width int) []string {
	maxW := minInt(width-4, 62)
	if maxW < 30 {
		maxW = maxInt(18, width-2)
	}
	innerW := maxInt(12, maxW-6)
	c := m.confirm
	lines := []string{
		warnStyle.Render("Confirm action"),
		"",
		selectedTitleStyle.Render(truncateWidth(c.Title, maxInt(8, innerW))),
		"",
		dimStyle.Render("Press Enter to confirm, Esc to cancel."),
	}
	card := warnCardStyle.Width(maxInt(10, maxW-2)).Render(strings.Join(lines, "\n"))
	return centerCard(card, width)
}

func centerCard(card string, width int) []string {
	lines := strings.Split(card, "\n")
	cardW := 0
	for _, line := range lines {
		if lw := lipgloss.Width(line); lw > cardW {
			cardW = lw
		}
	}
	left := maxInt(0, (width-cardW)/2)
	prefix := strings.Repeat(" ", left)
	for i := range lines {
		lines[i] = prefix + lines[i]
	}
	return lines
}

func (m *Model) viewPrompt() string {
	p := m.prompt
	w, _ := m.viewSize()
	kind := "Script"
	subtitle := p.Script.Title
	switch p.Kind {
	case "snippet":
		kind = "Snippet"
		subtitle = p.Snippet.Title
	case "plugin":
		kind = "Plugin"
		subtitle = firstNonEmpty(p.PluginActionLabel, p.PluginItemTitle)
	}
	body := []string{
		accentStyle.Render(kind) + faintStyle.Render("  ·  ") + selectedTitleStyle.Render(truncateWidth(subtitle, maxInt(8, w-16))),
		"",
		dimStyle.Render(fmt.Sprintf("Argument %d of %d", p.Index+1, len(p.Labels))),
		selectedTitleStyle.Render(truncateWidth(p.Labels[p.Index], maxInt(8, w-2))),
	}
	if p.Index > 0 {
		body = append(body, "")
		for i := 0; i < p.Index && i < len(p.Values); i++ {
			body = append(body, infoStyle.Render("✓ ")+dimStyle.Render(p.Labels[i]+": ")+textStyle.Render(p.Values[i]))
		}
	}
	body = append(body, "")
	inputView, cursorCol := renderTextInput(p.Input)
	inputRow := len(body)
	body = append(body, strings.Split(m.renderInputBox(inputView), "\n")...)
	m.cursorOK = true
	m.cursorX, m.cursorY = 2+cursorCol, inputRow+1
	return m.compose("", body, m.statusBar())
}

func (m *Model) viewPicker() string {
	p := m.picker
	w, h := m.viewSize()
	body := []string{
		accentStyle.Render("Open with") + faintStyle.Render("  ·  ") +
			selectedTitleStyle.Render(truncateWidth(p.File.Name, maxInt(8, w-16))),
		"",
	}
	inputView, cursorCol := renderTextInput(p.Input)
	inputRow := len(body)
	body = append(body, strings.Split(m.renderInputBox(inputView), "\n")...)
	m.cursorOK = true
	m.cursorX, m.cursorY = 2+cursorCol, inputRow+1
	body = append(body, "")
	availRows := maxInt(3, h-9)
	if len(p.Apps) == 0 {
		body = append(body, "  "+dimStyle.Render("No matching applications"))
	} else {
		window := minInt(maxInt(1, availRows), len(p.Apps))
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
			app := p.Apps[i]
			title := firstNonEmpty(app.DisplayName, app.Name)
			row := truncateWidth(title, maxInt(6, w-8))
			_, running := findRunning(app, m.running)
			if i == p.Selected {
				plain := selectionMarker + row
				if running {
					plain += "  ·  running"
				}
				line := selMarkerStyle.Render(selectionMarker) + selTitleStyle.Render(strings.TrimPrefix(plain, selectionMarker))
				if pad := maxInt(0, w-4) - lipgloss.Width(plain); pad > 0 {
					line += selBgStyle.Render(strings.Repeat(" ", pad))
				}
				body = append(body, line)
			} else {
				line := "  " + textStyle.Render(row)
				if running {
					line += dimStyle.Render("  ·  running")
				}
				body = append(body, line)
			}
		}
	}
	return m.compose("", body, m.statusBar())
}

func (m *Model) viewInlineOutput() string {
	out := m.output
	w, _ := m.viewSize()
	body := []string{
		accentStyle.Render("Script result") + faintStyle.Render("  ·  ") +
			selectedTitleStyle.Render(truncateWidth(out.Title, maxInt(8, w-18))),
		"",
	}
	summary := clipTextPreview(out.Text)
	if summary == "(empty text)" {
		summary = "(no output)"
	}
	body = append(body, selectedMarkerStyle.Render(selectionMarker)+selectedTitleStyle.Render(truncateWidth(summary, maxInt(6, w-6))))
	body = append(body, "", borderStyle.Render(strings.Repeat("─", maxInt(1, w-2))))
	for _, line := range wrapText(out.Text, maxInt(10, w-2)) {
		body = append(body, textStyle.Render(line))
	}
	if out.Error != "" {
		body = append(body, "", warnStyle.Render(out.Error))
	}
	return m.compose("", body, m.statusBar())
}

func (m *Model) viewFullOutput() string {
	out := m.output
	w, _ := m.viewSize()
	titleLine := accentStyle.Render("Output") + faintStyle.Render("  ·  ") +
		selectedTitleStyle.Render(truncateWidth(out.Title, maxInt(8, w-12)))
	if out.Error != "" {
		titleLine += "  " + warnStyle.Render(truncateWidth(out.Error, maxInt(6, w/3)))
	}
	box := outputBoxStyle.Width(maxInt(10, w-2)).Render(out.Viewport.View())
	return strings.Join([]string{titleLine, box, m.statusBar()}, "\n")
}

func (m *Model) resultPosition() string {
	if len(m.results) == 0 || m.output != nil || m.prompt != nil || m.picker != nil || m.actionPanel || m.confirm != nil || m.mode == ModeShell {
		return ""
	}
	return fmt.Sprintf("%d / %d", m.selected+1, len(m.results))
}

func (m *Model) statusLeft() string {
	if m.statusErr != "" {
		return "✗ " + m.statusErr
	}
	if m.statusInfo != "" {
		return "✓ " + m.statusInfo
	}
	base := ""
	switch m.mode {
	case ModeClipboard:
		state := "daemon offline"
		if m.daemonRunning {
			state = "daemon online"
		}
		filter := "all"
		if m.clipboardKind != "" {
			filter = m.clipboardKind
		}
		base = "filter: " + filter + "  ·  " + state
	case ModeFiles:
		source := "spotlight"
		for _, s := range m.cfg.Files.Sources {
			if s == "scan" {
				source = "directory scan"
				break
			}
		}
		base = "source: " + source
	case ModeShell:
		base = "shell: " + filepath.Base(m.shellPath())
		if m.shellScroll > 0 {
			base = fmt.Sprintf("scroll -%d  ·  %s", m.shellScroll, base)
		}
	}
	if pos := m.resultPosition(); pos != "" {
		if base == "" {
			return pos
		}
		return base + "  ·  " + pos
	}
	return base
}

func (m *Model) keyHints() string {
	key := prettyKey(m.cfg.Keys.ActionPanel)
	quitKey := prettyKey(m.quitKey())
	if m.mode == ModeShell {
		if m.shellScroll > 0 {
			return "PgDn / wheel down  ·  Ctrl+] launcher"
		}
		if m.shellSession != nil && m.shellSession.atShellPrompt() {
			return "PgUp / wheel scroll  ·  Esc / Ctrl+] launcher  ·  exit closes"
		}
		return "PgUp / wheel scroll  ·  Ctrl+] launcher  ·  exit closes"
	}
	if m.mode == ModePin {
		return "↑↓ move  ·  Enter pin/unpin  ·  Esc launcher"
	}
	if m.actionMode {
		return "↑↓ action  ·  Enter run  ·  Esc launcher"
	}
	switch {
	case m.confirm != nil:
		return "Enter confirm  ·  Esc cancel"
	case m.prompt != nil:
		return "Enter submit  ·  Esc cancel"
	case m.picker != nil:
		return "↑↓ select  ·  Enter open  ·  Esc cancel"
	case m.actionPanel:
		return "type to filter  ·  ↑↓ select  ·  Enter run  ·  Esc close"
	case m.output != nil:
		if m.output.Kind == "fullOutput" {
			return "↑↓ scroll  ·  Enter copy & exit  ·  Esc back"
		}
		return "Enter copy & exit  ·  Esc back"
	}
	if m.width < 72 {
		return fmt.Sprintf("↑↓  ·  ↵  ·  %s  ·  %s", key, quitKey)
	}
	if m.mode == ModeRoot {
		return fmt.Sprintf("↑↓ move  ·  Enter run  ·  %s actions  ·  %s quit", key, quitKey)
	}
	return fmt.Sprintf("↑↓ move  ·  Enter run  ·  %s actions  ·  Esc back", key)
}

func prettyKey(binding string) string {
	parts := strings.Split(strings.ToLower(strings.TrimSpace(binding)), "+")
	for i, p := range parts {
		if len(p) > 1 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		} else {
			parts[i] = strings.ToUpper(p)
		}
	}
	return strings.Join(parts, "+")
}

func (m *Model) statusBar() string {
	w, _ := m.viewSize()
	return m.statusLine(w)
}

func (m *Model) statusLine(w int) string {
	hints := m.keyHints()
	left := m.statusLeft()
	if (m.statusErr != "" || m.statusInfo != "") && lipgloss.Width(left)+2+lipgloss.Width(hints) > w {
		hints = ""
	}
	if lipgloss.Width(hints)+2 >= w {
		hints = ""
	}
	maxLeft := w - lipgloss.Width(hints)
	if hints != "" {
		maxLeft -= 2
	}
	left = truncateWidth(left, maxInt(0, maxLeft))
	lw, hw := lipgloss.Width(left), lipgloss.Width(hints)
	gap := w - lw - hw
	if gap < 0 {
		gap = 0
	}
	line := left + strings.Repeat(" ", gap) + hints
	style := lipgloss.NewStyle().Foreground(colMuted)
	if m.statusErr != "" {
		style = style.Foreground(colDanger).Bold(true)
	} else if m.statusInfo != "" {
		style = style.Foreground(colSuccess)
	}
	return style.Render(line)
}

// layout helpers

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
		line := []rune(raw)
		for len(line) > 0 {
			if lipgloss.Width(string(line)) <= width {
				out = append(out, string(line))
				break
			}
			used, end := 0, 0
			for end < len(line) {
				rw := lipgloss.Width(string(line[end]))
				if used+rw > width {
					break
				}
				used += rw
				end++
			}
			if end == 0 {
				end = 1
			}
			cut := end
			spaceBreak, slashBreak := -1, -1
			for i := end - 1; i > 0; i-- {
				if spaceBreak < 0 && (line[i] == ' ' || line[i] == '\t') {
					spaceBreak = i
				}
				if slashBreak < 0 && line[i] == '/' {
					slashBreak = i
				}
				if spaceBreak >= 0 && slashBreak >= 0 {
					break
				}
			}
			if slashBreak > 0 && (spaceBreak <= 0 || slashBreak-spaceBreak > width/2) {
				cut = slashBreak + 1
				out = append(out, string(line[:cut]))
				line = line[cut:]
				continue
			}
			if spaceBreak > 0 {
				out = append(out, strings.TrimRight(string(line[:spaceBreak]), " "))
				line = []rune(strings.TrimLeft(string(line[spaceBreak:]), " "))
				continue
			}
			out = append(out, string(line[:cut]))
			line = line[cut:]
		}
	}
	return out
}

func fitHeight(lines []string, height int) []string {
	if height < 1 {
		height = 1
	}
	out := make([]string, 0, height)
	if len(lines) > height {
		return lines[:height]
	}
	out = append(out, lines...)
	for len(out) < height {
		out = append(out, "")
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

func truncateWidth(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= width {
		return s
	}
	if width == 1 {
		return "…"
	}
	var b strings.Builder
	used := 0
	for _, r := range s {
		rw := lipgloss.Width(string(r))
		if used+rw > width-1 {
			break
		}
		b.WriteRune(r)
		used += rw
	}
	b.WriteString("…")
	return b.String()
}
