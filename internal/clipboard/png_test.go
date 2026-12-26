package clipboard

import (
	"bytes"
	"encoding/base64"
	"testing"
)

// Fixtures generated from a plain 8x8 PNG: badGamma carries the gAMA chunk
// (219998, gamma 2.2) that NSBitmapImageRep writes on re-encode; goodGamma
// carries the standard sRGB file gamma 45455.
const (
	noGammaPNG  = "iVBORw0KGgoAAAANSUhEUgAAAAgAAAAICAIAAABLbSncAAAAGUlEQVR4nGIRPJHCgA0wYRUdtBKAAAAA///+OwFQhc1MeQAAAABJRU5ErkJggg=="
	badGammaPNG = "iVBORw0KGgoAAAANSUhEUgAAAAgAAAAICAIAAABLbSncAAAABGdBTUEAA1teXP8meAAAABlJREFUeJxiETyRwoANMGEVHbQSgAAAAP///jsBUIXNTHkAAAAASUVORK5CYII="
	goodPNG     = "iVBORw0KGgoAAAANSUhEUgAAAAgAAAAICAIAAABLbSncAAAABGdBTUEAALGPC/xhBQAAABlJREFUeJxiETyRwoANMGEVHbQSgAAAAP///jsBUIXNTHkAAAAASUVORK5CYII="
)

func mustBase64(t *testing.T, s string) []byte {
	t.Helper()
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestNormalizePNGGammaRewritesCocoaGamma(t *testing.T) {
	out := normalizePNGGamma(mustBase64(t, badGammaPNG))
	want := mustBase64(t, goodPNG)
	if !bytes.Equal(out, want) {
		t.Fatalf("normalizePNGGamma(badGammaPNG) did not produce the standard sRGB gAMA PNG")
	}
}

func TestNormalizePNGGammaLeavesOtherPNGsAlone(t *testing.T) {
	for name, fixture := range map[string]string{"noGamma": noGammaPNG, "good": goodPNG} {
		in := mustBase64(t, fixture)
		out := normalizePNGGamma(in)
		if !bytes.Equal(out, in) {
			t.Errorf("normalizePNGGamma(%s) changed the bytes", name)
		}
	}
	for name, in := range map[string][]byte{"empty": nil, "garbage": []byte("not a png")} {
		if out := normalizePNGGamma(in); !bytes.Equal(out, in) {
			t.Errorf("normalizePNGGamma(%s) changed the bytes", name)
		}
	}
}
