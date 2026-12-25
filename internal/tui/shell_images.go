package tui

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"hash/fnv"
	"image"
	"math"
	"os"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi/kitty"
	"github.com/charmbracelet/x/ansi/sixel"
)

type shellImage struct {
	key         string
	img         image.Image
	x, y        int
	cols, rows  int
	kittyID     int
	placementID int
}

type kittyUpload struct {
	opts kitty.Options
	data strings.Builder
}

func (s *shellSession) writeEmu(data []byte) {
	if len(data) == 0 || s.emu == nil {
		return
	}
	_, _ = s.emu.Write(data)
}

func graphicsSequenceEnd(buf []byte) int {
	for i := 2; i < len(buf); i++ {
		if buf[i] == 0x9c {
			return i + 1
		}
		if buf[i] == 0x1b {
			if i+1 >= len(buf) {
				return -1
			}
			if buf[i+1] == '\\' {
				return i + 2
			}
		}
	}
	return -1
}

func nextGraphicsStart(buf []byte) int {
	for i := 0; i+1 < len(buf); i++ {
		if buf[i] == 0x1b && (buf[i+1] == '_' || buf[i+1] == 'P') {
			return i
		}
	}
	return -1
}

func (s *shellSession) writeOutput(data []byte) {
	if len(data) == 0 || s.emu == nil {
		return
	}
	buf := append(s.outputBuf, data...)
	s.outputBuf = nil
	for len(buf) > 0 {
		start := nextGraphicsStart(buf)
		if start < 0 {
			if buf[len(buf)-1] == 0x1b {
				s.writeEmu(buf[:len(buf)-1])
				s.outputBuf = append(s.outputBuf, 0x1b)
				return
			}
			s.writeEmu(buf)
			return
		}
		if start > 0 {
			s.writeEmu(buf[:start])
			buf = buf[start:]
		}
		end := graphicsSequenceEnd(buf)
		if end < 0 {
			s.outputBuf = append(s.outputBuf, buf...)
			return
		}
		seq := buf[:end]
		buf = buf[end:]
		if !s.handleGraphicsSequence(seq) {
			s.writeEmu(seq)
		}
	}
}

func (s *shellSession) handleGraphicsSequence(seq []byte) bool {
	if len(seq) < 3 {
		return false
	}
	bodyEnd := len(seq)
	if seq[len(seq)-1] == 0x9c {
		bodyEnd--
	} else if len(seq) >= 2 && seq[len(seq)-2] == 0x1b && seq[len(seq)-1] == '\\' {
		bodyEnd -= 2
	}
	if bodyEnd <= 2 {
		return false
	}
	body := seq[2:bodyEnd]
	switch seq[1] {
	case '_':
		if body[0] != 'G' {
			return false
		}
		return s.handleKittyAPC(body[1:])
	case 'P':
		q := bytes.IndexByte(body, 'q')
		if q < 0 {
			return false
		}
		for _, c := range body[:q] {
			if (c < '0' || c > '9') && c != ';' {
				return false
			}
		}
		return s.handleSixelData(body[q+1:])
	default:
		return false
	}
}

func applyRawKittyOptions(opts *kitty.Options, raw string) {
	for _, part := range strings.Split(raw, ",") {
		key, value, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		if key == "C" {
			if n, err := strconv.Atoi(value); err == nil {
				opts.DoNotMoveCursor = n == 1
			}
		}
	}
}

func kittyChunkFlag(raw string) int {
	for _, part := range strings.Split(raw, ",") {
		if !strings.HasPrefix(part, "m=") {
			continue
		}
		value, err := strconv.Atoi(strings.TrimPrefix(part, "m="))
		if err == nil {
			return value
		}
	}
	return 0
}

func (s *shellSession) collectKittyPayload(opts kitty.Options, chunk int, payload string) (kitty.Options, string, bool) {
	s.imageMu.Lock()
	defer s.imageMu.Unlock()
	if chunk == 1 {
		if s.kittyUpload == nil {
			s.kittyUpload = &kittyUpload{opts: opts}
		}
		s.kittyUpload.data.WriteString(payload)
		return kitty.Options{}, "", false
	}
	if s.kittyUpload != nil {
		finalOpts := s.kittyUpload.opts
		finalOpts.Chunk = false
		s.kittyUpload.data.WriteString(payload)
		data := s.kittyUpload.data.String()
		s.kittyUpload = nil
		return finalOpts, data, true
	}
	return opts, payload, true
}

func decodeBase64Text(text string) ([]byte, error) {
	var b strings.Builder
	for _, r := range text {
		if r == ' ' || r == '\n' || r == '\r' || r == '\t' {
			continue
		}
		b.WriteRune(r)
	}
	return base64.StdEncoding.DecodeString(b.String())
}

func decodeKittyImage(opts kitty.Options, payload string) (image.Image, error) {
	raw, err := decodeBase64Text(payload)
	if err != nil {
		return nil, err
	}
	switch opts.Transmission {
	case kitty.File, kitty.TempFile:
		path := strings.TrimSpace(string(raw))
		if path == "" {
			return nil, os.ErrInvalid
		}
		raw, err = os.ReadFile(path)
		if err != nil {
			return nil, err
		}
	case 0, kitty.Direct:
	default:
		return nil, os.ErrInvalid
	}
	dec := kitty.Decoder{
		Decompress: opts.Compression == kitty.Zlib,
		Format:     opts.Format,
		Width:      opts.ImageWidth,
		Height:     opts.ImageHeight,
	}
	return dec.Decode(bytes.NewReader(raw))
}

func (s *shellSession) cellPixelSize() (int, int) {
	w, h := s.cellWidth, s.cellHeight
	if w <= 0 {
		w = defaultCellWidth
	}
	if h <= 0 {
		h = defaultCellHeight
	}
	return w, h
}

func (s *shellSession) shellImageCellBox(img image.Image, opts kitty.Options) (int, int) {
	if img == nil {
		return 0, 0
	}
	bounds := img.Bounds()
	if bounds.Dx() <= 0 || bounds.Dy() <= 0 {
		return 0, 0
	}
	cellW, cellH := s.cellPixelSize()
	pixW, pixH := bounds.Dx(), bounds.Dy()
	dispW, dispH := pixW, pixH
	if opts.Width > 0 {
		dispW = opts.Width
	}
	if opts.Height > 0 {
		dispH = opts.Height
	}
	cols, rows := opts.Columns, opts.Rows
	switch {
	case cols > 0 && rows > 0:
	case cols > 0:
		rows = int(math.Ceil(float64(cols) * float64(cellW) * float64(dispH) / (float64(cellH) * float64(dispW))))
	case rows > 0:
		cols = int(math.Ceil(float64(rows) * float64(cellH) * float64(dispW) / (float64(cellW) * float64(dispH))))
	default:
		cols = int(math.Ceil(float64(dispW) / float64(cellW)))
		rows = int(math.Ceil(float64(dispH) / float64(cellH)))
	}
	cols = maxInt(1, cols)
	rows = maxInt(1, rows)
	return cols, rows
}

func (s *shellSession) appendImage(img image.Image, x, y, cols, rows, kittyID, placementID int) {
	s.imageMu.Lock()
	defer s.imageMu.Unlock()
	s.imageSeq++
	s.images = append(s.images, shellImage{
		key:         fmt.Sprintf("shell-image-%d", s.imageSeq),
		img:         img,
		x:           x,
		y:           y,
		cols:        cols,
		rows:        rows,
		kittyID:     kittyID,
		placementID: placementID,
	})
}

func (s *shellSession) displayShellImage(img image.Image, opts kitty.Options) {
	if img == nil {
		return
	}
	cols, rows := s.shellImageCellBox(img, opts)
	if cols <= 0 || rows <= 0 {
		return
	}
	pos := s.emu.CursorPosition()
	s.appendImage(img, pos.X, pos.Y, cols, rows, opts.ID, opts.PlacementID)
	if !opts.DoNotMoveCursor {
		s.writeEmu([]byte(fmt.Sprintf("\x1b[%dB\x1b[%dC", rows, cols)))
	}
}

func (s *shellSession) storeKittyImage(id int, img image.Image) {
	s.imageMu.Lock()
	defer s.imageMu.Unlock()
	if s.kittyImages == nil {
		s.kittyImages = map[int]image.Image{}
	}
	s.kittyImages[id] = img
}

func (s *shellSession) storedKittyImage(id int) (image.Image, bool) {
	s.imageMu.Lock()
	defer s.imageMu.Unlock()
	img, ok := s.kittyImages[id]
	return img, ok
}

func (s *shellSession) deleteKittyImages(opts kitty.Options) {
	mode := opts.Delete
	if mode == 0 {
		mode = kitty.DeleteAll
	}
	s.imageMu.Lock()
	defer s.imageMu.Unlock()
	switch mode {
	case kitty.DeleteAll:
		s.images = nil
		if opts.DeleteResources {
			s.kittyImages = nil
		}
	case kitty.DeleteID:
		filtered := s.images[:0]
		for _, im := range s.images {
			if im.kittyID == opts.ID && (opts.PlacementID == 0 || im.placementID == opts.PlacementID) {
				continue
			}
			filtered = append(filtered, im)
		}
		s.images = filtered
		if opts.DeleteResources {
			delete(s.kittyImages, opts.ID)
		}
	}
}

func (s *shellSession) handleKittyAPC(body []byte) bool {
	rawOpts := string(body)
	payload := ""
	if semi := bytes.IndexByte(body, ';'); semi >= 0 {
		rawOpts = string(body[:semi])
		payload = string(body[semi+1:])
	}
	var opts kitty.Options
	if err := opts.UnmarshalText([]byte(rawOpts)); err != nil {
		return true
	}
	applyRawKittyOptions(&opts, rawOpts)
	if opts.Action == 0 {
		opts.Action = kitty.Transmit
	}
	finalOpts, data, done := s.collectKittyPayload(opts, kittyChunkFlag(rawOpts), payload)
	if !done {
		return true
	}
	switch finalOpts.Action {
	case kitty.Query:
		return true
	case kitty.Delete:
		s.deleteKittyImages(finalOpts)
		return true
	case kitty.Put:
		if img, ok := s.storedKittyImage(finalOpts.ID); ok {
			s.displayShellImage(img, finalOpts)
		}
		return true
	case kitty.Transmit, kitty.TransmitAndPut:
		img, err := decodeKittyImage(finalOpts, data)
		if err != nil || img == nil {
			return true
		}
		if finalOpts.ID != 0 {
			s.storeKittyImage(finalOpts.ID, img)
		}
		if finalOpts.Action == kitty.TransmitAndPut {
			s.displayShellImage(img, finalOpts)
		}
		return true
	default:
		return true
	}
}

func (s *shellSession) handleSixelData(data []byte) bool {
	img, err := (&sixel.Decoder{}).Decode(bytes.NewReader(data))
	if err != nil || img == nil {
		return true
	}
	cols, rows := s.shellImageCellBox(img, kitty.Options{})
	if cols <= 0 || rows <= 0 {
		return true
	}
	pos := s.emu.CursorPosition()
	s.appendImage(img, pos.X, pos.Y, cols, rows, 0, 0)
	s.writeEmu([]byte(fmt.Sprintf("\x1b[%dB", rows)))
	return true
}

func (s *shellSession) clearImages() {
	s.imageMu.Lock()
	defer s.imageMu.Unlock()
	s.images = nil
	s.kittyImages = nil
	s.kittyUpload = nil
}

func (s *shellSession) imageSnapshot() []shellImage {
	s.imageMu.Lock()
	defer s.imageMu.Unlock()
	out := make([]shellImage, len(s.images))
	copy(out, s.images)
	return out
}

func (m *Model) shellImages(width, bodyH int) []tea.Image {
	s := m.shellSession
	if s == nil || m.shellScroll > 0 || !m.imageSupportKnown {
		return nil
	}
	list := s.imageSnapshot()
	if len(list) == 0 {
		return nil
	}
	innerW := maxInt(1, width-4)
	innerH := maxInt(1, bodyH-2)
	originX, originY := shellContentOrigin()
	clip := image.Rect(originX, originY, originX+innerW, originY+innerH)
	out := make([]tea.Image, 0, len(list))
	for _, im := range list {
		if im.x >= innerW || im.y >= innerH {
			continue
		}
		out = append(out, tea.Image{
			Image:  im.img,
			Key:    im.key,
			X:      originX + im.x,
			Y:      originY + im.y,
			Width:  im.cols,
			Height: im.rows,
			Clip:   &clip,
		})
	}
	return out
}

func (m *Model) shellImageToken() string {
	s := m.shellSession
	if s == nil || m.shellScroll > 0 || !m.imageSupportKnown {
		return ""
	}
	s.imageMu.Lock()
	defer s.imageMu.Unlock()
	if len(s.images) == 0 {
		return ""
	}
	h := fnv.New32a()
	fmt.Fprintf(h, "%d|%d", m.imageEpoch, len(s.images))
	for _, im := range s.images {
		fmt.Fprintf(h, "|%s:%d:%d", im.key, im.cols, im.rows)
	}
	n := 1 + int(h.Sum32()%256)
	return "\x1b[" + strings.Repeat("0;", n-1) + "0m"
}
