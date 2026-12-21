//go:build darwin && cgo

package daemon

/*
#cgo LDFLAGS: -framework CoreServices -framework CoreFoundation
#include <stdlib.h>
int tc_start_watch(const char **paths, int count, double latency);
void tc_stop_watch(void);
*/
import "C"

import (
	"context"
	"errors"
	"sync"
	"unsafe"
)

var (
	watchMu       sync.Mutex
	watchCallback func()
)

//export goFSEventsChanged
func goFSEventsChanged() {
	watchMu.Lock()
	cb := watchCallback
	watchMu.Unlock()
	if cb != nil {
		cb()
	}
}

// watchDirs starts an FSEvents stream for dirs and calls onChange on any
// change. The returned stop func is idempotent.
func watchDirs(ctx context.Context, dirs []string, onChange func()) (func(), error) {
	if len(dirs) == 0 {
		return func() {}, nil
	}
	watchMu.Lock()
	watchCallback = onChange
	watchMu.Unlock()

	cPaths := make([]*C.char, len(dirs))
	for i, dir := range dirs {
		cPaths[i] = C.CString(dir)
	}
	defer func() {
		for _, p := range cPaths {
			C.free(unsafe.Pointer(p))
		}
	}()

	rc := C.tc_start_watch(&cPaths[0], C.int(len(cPaths)), 0.25)
	if rc != 0 {
		watchMu.Lock()
		watchCallback = nil
		watchMu.Unlock()
		return nil, errors.New("FSEvents watch failed to start")
	}
	var once sync.Once
	stop := func() {
		once.Do(func() {
			C.tc_stop_watch()
			watchMu.Lock()
			watchCallback = nil
			watchMu.Unlock()
		})
	}
	go func() {
		<-ctx.Done()
		stop()
	}()
	return stop, nil
}
