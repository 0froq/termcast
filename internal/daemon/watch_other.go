//go:build !darwin || !cgo

package daemon

import "context"

func watchDirs(ctx context.Context, dirs []string, onChange func()) (func(), error) {
	return func() {}, nil
}
