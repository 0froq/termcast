//go:build darwin && cgo

package apps

import (
	"bytes"
	"image/png"
	"os"
	"testing"
)

func TestIconPNG(t *testing.T) {
	path := "/System/Applications/Calculator.app"
	if _, err := os.Stat(path); err != nil {
		t.Skip("Calculator.app not available")
	}
	data, err := IconPNG(path, 64)
	if err != nil {
		t.Fatalf("IconPNG: %v", err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode icon PNG: %v", err)
	}
	if b := img.Bounds(); b.Dx() != 64 || b.Dy() != 64 {
		t.Fatalf("icon size = %dx%d, want 64x64", b.Dx(), b.Dy())
	}
}
