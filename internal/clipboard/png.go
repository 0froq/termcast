package clipboard

import (
	"encoding/binary"
	"hash/crc32"
)

const (
	pngSignature = "\x89PNG\r\n\x1a\n"
	// cocoaGamma is the gAMA value (gamma 2.2) that macOS
	// NSBitmapImageRep writes when it re-encodes a PNG. Color-managed
	// viewers then brighten the image, so it looks washed out.
	cocoaGamma = 219998
	// srgbGamma is the standard PNG file gamma (1/2.2).
	srgbGamma = 45455
)

// normalizePNGGamma rewrites the bogus gamma 2.2 gAMA chunk written by macOS
// NSBitmapImageRep to the standard sRGB file gamma. Pixel data and every
// other chunk stay byte-identical. Unrecognized or malformed input is
// returned unchanged.
func normalizePNGGamma(data []byte) []byte {
	if len(data) < len(pngSignature) || string(data[:len(pngSignature)]) != pngSignature {
		return data
	}
	off := len(pngSignature)
	for off+8 <= len(data) {
		length := int(binary.BigEndian.Uint32(data[off : off+4]))
		ctype := string(data[off+4 : off+8])
		if length < 0 || off+8+length+4 > len(data) {
			return data
		}
		end := off + 8 + length + 4
		if ctype == "gAMA" && length == 4 && binary.BigEndian.Uint32(data[off+8:off+12]) == cocoaGamma {
			out := make([]byte, len(data))
			copy(out, data)
			binary.BigEndian.PutUint32(out[off+8:off+12], srgbGamma)
			binary.BigEndian.PutUint32(out[end-4:end], crc32.ChecksumIEEE(out[off+4:off+8+length]))
			return out
		}
		if ctype == "IEND" {
			break
		}
		off = end
	}
	return data
}
