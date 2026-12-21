//go:build darwin && cgo

package clipboard

/*
#cgo LDFLAGS: -framework Cocoa -framework Foundation
#include <stdlib.h>
char* tc_pb_snapshot_json(void);
char* tc_pb_read_text(void);
int tc_pb_write_text(const char* text);
int tc_pb_write_png(const unsigned char* data, long len);
int tc_pb_read_png(unsigned char** out_data, long* out_len, int* out_width, int* out_height);
void tc_free_bytes(void* p);
*/
import "C"

import (
	"encoding/json"
	"errors"
	"os"
	"unsafe"
)

// ErrNoImage means the pasteboard holds no image data.
var ErrNoImage = errors.New("clipboard: no image on pasteboard")

type darwinPasteboard struct{}

// Default returns the macOS NSPasteboard implementation.
func Default() Pasteboard { return darwinPasteboard{} }

func (darwinPasteboard) Snapshot() (Snapshot, error) {
	p := C.tc_pb_snapshot_json()
	if p == nil {
		return Snapshot{}, errors.New("clipboard: snapshot failed")
	}
	defer C.free(unsafe.Pointer(p))
	var raw struct {
		ChangeCount  int64    `json:"change_count"`
		Types        []string `json:"types"`
		HasText      bool     `json:"has_text"`
		HasImage     bool     `json:"has_image"`
		SourceApp    string   `json:"source_app"`
		SourceBundle string   `json:"source_bundle"`
	}
	if err := json.Unmarshal([]byte(C.GoString(p)), &raw); err != nil {
		return Snapshot{}, err
	}
	return Snapshot{
		ChangeCount:  raw.ChangeCount,
		Types:        raw.Types,
		HasText:      raw.HasText,
		HasImage:     raw.HasImage,
		SourceApp:    raw.SourceApp,
		SourceBundle: raw.SourceBundle,
	}, nil
}

func (darwinPasteboard) ReadText() (string, error) {
	p := C.tc_pb_read_text()
	if p == nil {
		return "", nil
	}
	defer C.free(unsafe.Pointer(p))
	return C.GoString(p), nil
}

func (darwinPasteboard) WriteText(text string) error {
	cs := C.CString(text)
	defer C.free(unsafe.Pointer(cs))
	if C.tc_pb_write_text(cs) != 0 {
		return errors.New("clipboard: write failed")
	}
	return nil
}

// WriteImageFile writes the PNG file at path to the pasteboard so pasting
// image history items puts the image itself back on the clipboard.
func WriteImageFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return errors.New("clipboard: empty image")
	}
	if C.tc_pb_write_png((*C.uchar)(unsafe.Pointer(&data[0])), C.long(len(data))) != 0 {
		return errors.New("clipboard: image write failed")
	}
	return nil
}

func (darwinPasteboard) ReadImagePNG() ([]byte, int, int, error) {
	var data *C.uchar
	var length C.long
	var width, height C.int
	rc := C.tc_pb_read_png(&data, &length, &width, &height)
	switch rc {
	case 0:
	case 1:
		return nil, 0, 0, ErrNoImage
	default:
		return nil, 0, 0, errors.New("clipboard: image conversion failed")
	}
	if data == nil || length <= 0 {
		return nil, 0, 0, ErrNoImage
	}
	defer C.tc_free_bytes(unsafe.Pointer(data))
	out := C.GoBytes(unsafe.Pointer(data), C.int(length))
	return out, int(width), int(height), nil
}
