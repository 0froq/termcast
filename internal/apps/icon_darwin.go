//go:build darwin && cgo

package apps

/*
#cgo LDFLAGS: -framework Cocoa
#include <stdlib.h>
char* tc_app_icon_png(const char* path, int size, int* outLen);
*/
import "C"

import (
	"errors"
	"os"
	"unsafe"
)

// IconPNG returns the application's icon as a square PNG of size pixels.
func IconPNG(appPath string, size int) ([]byte, error) {
	if appPath == "" {
		return nil, errors.New("app icon unavailable")
	}
	if _, err := os.Stat(appPath); err != nil {
		return nil, err
	}
	if size <= 0 {
		size = 128
	}
	cpath := C.CString(appPath)
	defer C.free(unsafe.Pointer(cpath))
	var outLen C.int
	p := C.tc_app_icon_png(cpath, C.int(size), &outLen)
	if p == nil || outLen <= 0 {
		return nil, errors.New("app icon unavailable")
	}
	defer C.free(unsafe.Pointer(p))
	return C.GoBytes(unsafe.Pointer(p), outLen), nil
}
