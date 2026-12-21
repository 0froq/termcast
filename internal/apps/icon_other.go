//go:build !darwin || !cgo

package apps

import "errors"

// IconPNG returns the application's icon as a square PNG of size pixels.
func IconPNG(appPath string, size int) ([]byte, error) {
	return nil, errors.New("app icons are unavailable on this platform")
}
