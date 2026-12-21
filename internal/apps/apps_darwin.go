//go:build darwin && cgo

package apps

/*
#cgo LDFLAGS: -framework Cocoa
#include <stdlib.h>
char* tc_running_apps_json(void);
int tc_quit_app(int pid, int force);
*/
import "C"

import (
	"errors"
	"fmt"
	"unsafe"
)

// Running lists running applications via NSWorkspace.
func Running() ([]RunningApp, error) {
	p := C.tc_running_apps_json()
	if p == nil {
		return nil, errors.New("running apps unavailable")
	}
	defer C.free(unsafe.Pointer(p))
	return parseRunningApps([]byte(C.GoString(p)))
}

// Quit asks the running application with pid to terminate, or force-terminates
// it when force is true.
func Quit(pid int, force bool) error {
	f := C.int(0)
	if force {
		f = 1
	}
	code := int(C.tc_quit_app(C.int(pid), f))
	switch code {
	case 0:
		return nil
	case 1:
		return fmt.Errorf("app with pid %d is not running", pid)
	default:
		return fmt.Errorf("failed to quit app with pid %d", pid)
	}
}
