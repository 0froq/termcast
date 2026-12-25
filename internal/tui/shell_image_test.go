package tui

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"testing"

	"charm.land/cvt"
	"github.com/charmbracelet/x/ansi/sixel"

	"github.com/0froq/termcast/internal/config"
)

func newShellImageTestModel(t *testing.T) *Model {
	t.Helper()
	s := &shellSession{
		emu:        cvt.NewSafeEmulator(40, 10),
		cols:       40,
		rows:       10,
		cellWidth:  10,
		cellHeight: 20,
	}
	s.trackMouseModes()
	return &Model{
		mode:              ModeShell,
		width:             80,
		height:            24,
		cfg:               config.Default(),
		imageSupportKnown: true,
		cellWidth:         10,
		cellHeight:        20,
		shellSession:      s,
	}
}

func testPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 255, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestShellKittyImageDecodesPlacesAndMovesCursor(t *testing.T) {
	m := newShellImageTestModel(t)
	s := m.shellSession
	payload := base64.StdEncoding.EncodeToString(testPNG(t, 20, 10))
	s.writeOutput([]byte("\x1b[2;3H"))
	s.writeOutput([]byte(fmt.Sprintf("\x1b_Ga=T,f=100,i=7;%s\x1b\\", payload)))

	images := s.imageSnapshot()
	if len(images) != 1 {
		t.Fatalf("shell images = %d, want 1", len(images))
	}
	if images[0].x != 2 || images[0].y != 1 || images[0].cols != 2 || images[0].rows != 1 {
		t.Fatalf("image placement = %+v, want x=2 y=1 cols=2 rows=1", images[0])
	}
	pos := s.emu.CursorPosition()
	if pos.X != 4 || pos.Y != 2 {
		t.Fatalf("cursor after kitty image = %d,%d, want 4,2", pos.X, pos.Y)
	}

	rendered := m.shellImages(44, 12)
	if len(rendered) != 1 {
		t.Fatalf("rendered images = %d, want 1", len(rendered))
	}
	img := rendered[0]
	originX, originY := shellContentOrigin()
	if img.X != originX+2 || img.Y != originY+1 || img.Width != 2 || img.Height != 1 {
		t.Fatalf("tea image placement = X%d Y%d %dx%d, want X%d Y%d 2x1",
			img.X, img.Y, img.Width, img.Height, originX+2, originY+1)
	}
	if img.Clip == nil || img.Clip.Dx() != 40 || img.Clip.Dy() != 10 {
		t.Fatalf("clip = %+v, want 40x10 shell content", img.Clip)
	}
	m.width, m.height = 44, 15
	view := m.View()
	if len(view.Images) != 1 || view.Images[0].X != originX+2 || view.Images[0].Y != originY+1 {
		t.Fatalf("view images = %+v, want one at %d,%d", view.Images, originX+2, originY+1)
	}
}

func TestShellKittyImageChunkedAndC1(t *testing.T) {
	m := newShellImageTestModel(t)
	s := m.shellSession
	payload := base64.StdEncoding.EncodeToString(testPNG(t, 10, 20))
	half := len(payload) / 2
	if half%4 != 0 {
		half -= half % 4
	}
	s.writeOutput([]byte("\x1b[1;1H"))
	first := fmt.Sprintf("\x1b_Ga=T,f=100,i=9,C=1,m=1;%s\x1b\\", payload[:half])
	second := fmt.Sprintf("\x1b_Gm=0;%s\x1b\\", payload[half:])
	// Split one sequence across writes to exercise output buffering too.
	full := []byte(first + second)
	s.writeOutput(full[:len(first)+4])
	if len(s.imageSnapshot()) != 0 {
		t.Fatal("image appeared before chunked upload finished")
	}
	s.writeOutput(full[len(first)+4:])
	images := s.imageSnapshot()
	if len(images) != 1 {
		t.Fatalf("chunked kitty images = %d, want 1", len(images))
	}
	if images[0].cols != 1 || images[0].rows != 1 {
		t.Fatalf("chunked image box = %dx%d, want 1x1", images[0].cols, images[0].rows)
	}
	if pos := s.emu.CursorPosition(); pos.X != 0 || pos.Y != 0 {
		t.Fatalf("cursor with C=1 = %d,%d, want 0,0", pos.X, pos.Y)
	}
}

func TestShellKittyPutAndDelete(t *testing.T) {
	m := newShellImageTestModel(t)
	s := m.shellSession
	payload := base64.StdEncoding.EncodeToString(testPNG(t, 10, 20))
	s.writeOutput([]byte(fmt.Sprintf("\x1b_Ga=t,f=100,i=5;%s\x1b\\", payload)))
	if len(s.imageSnapshot()) != 0 {
		t.Fatal("transmit-only kitty image was displayed")
	}
	s.writeOutput([]byte("\x1b[3;3H\x1b_Ga=p,i=5,c=3,r=2,C=1\x1b\\"))
	images := s.imageSnapshot()
	if len(images) != 1 || images[0].x != 2 || images[0].y != 2 || images[0].cols != 3 || images[0].rows != 2 {
		t.Fatalf("put image = %+v, want 2,2 3x2", images)
	}
	s.writeOutput([]byte("\x1b_Ga=d,d=a\x1b\\"))
	if len(s.imageSnapshot()) != 0 {
		t.Fatal("kitty delete-all did not remove images")
	}
}

func TestShellSixelImageDecodesPlacesAndMovesCursor(t *testing.T) {
	m := newShellImageTestModel(t)
	s := m.shellSession
	img := image.NewRGBA(image.Rect(0, 0, 10, 6))
	for y := 0; y < 6; y++ {
		for x := 0; x < 10; x++ {
			img.SetRGBA(x, y, color.RGBA{G: 255, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := (&sixel.Encoder{}).Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	seq := append([]byte("\x1bPq"), buf.Bytes()...)
	seq = append(seq, '\x1b', '\\')
	s.writeOutput(seq)
	images := s.imageSnapshot()
	if len(images) != 1 {
		t.Fatalf("sixel images = %d, want 1", len(images))
	}
	if images[0].x != 0 || images[0].y != 0 || images[0].cols != 1 || images[0].rows != 1 {
		t.Fatalf("sixel placement = %+v, want 0,0 1x1", images[0])
	}
	if pos := s.emu.CursorPosition(); pos.Y != 1 {
		t.Fatalf("cursor after sixel = %d,%d, want row 1", pos.X, pos.Y)
	}
}

func TestShellImagesClearOnAltScreenAndErase(t *testing.T) {
	m := newShellImageTestModel(t)
	s := m.shellSession
	payload := base64.StdEncoding.EncodeToString(testPNG(t, 10, 20))
	seq := fmt.Sprintf("\x1b_Ga=T,f=100,i=1;%s\x1b\\", payload)
	s.writeOutput([]byte(seq))
	if len(s.imageSnapshot()) != 1 {
		t.Fatal("setup image missing")
	}
	s.writeOutput([]byte("\x1b[2J"))
	if len(s.imageSnapshot()) != 0 {
		t.Fatal("erase display did not clear shell images")
	}
	s.writeOutput([]byte(seq))
	s.writeOutput([]byte("\x1b[?1049h"))
	if len(s.imageSnapshot()) != 0 {
		t.Fatal("entering alt screen did not clear shell images")
	}
	if got := m.shellImages(80, 21); len(got) != 0 {
		t.Fatalf("rendered images after clear = %d, want 0", len(got))
	}
}
