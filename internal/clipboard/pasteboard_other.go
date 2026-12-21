//go:build !darwin || !cgo

package clipboard

import "errors"

var errUnsupported = errors.New("clipboard access is only supported on macOS with cgo")

type unsupportedPasteboard struct{}

// Default returns an unavailable pasteboard on non-macOS builds.
func Default() Pasteboard { return unsupportedPasteboard{} }

func (unsupportedPasteboard) Snapshot() (Snapshot, error) { return Snapshot{}, errUnsupported }

func (unsupportedPasteboard) ReadText() (string, error) { return "", errUnsupported }

func (unsupportedPasteboard) ReadImagePNG() ([]byte, int, int, error) {
	return nil, 0, 0, errUnsupported
}

func (unsupportedPasteboard) WriteText(text string) error { return errUnsupported }
