//go:build darwin && !cgo

package apps

import "errors"

func Running() ([]RunningApp, error) { return nil, nil }

func Quit(pid int, force bool) error {
	return errors.New("quit requires a cgo build on macOS")
}
