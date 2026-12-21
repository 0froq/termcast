//go:build !darwin

package apps

import "errors"

func Running() ([]RunningApp, error) { return nil, nil }

func Quit(pid int, force bool) error {
	return errors.New("quitting apps is only supported on macOS")
}
