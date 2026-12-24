package og

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestExtractURL(t *testing.T) {
	cases := []struct {
		text string
		want string
		ok   bool
	}{
		{text: "https://example.com/a", want: "https://example.com/a", ok: true},
		{text: "  http://example.com/x?y=1  ", want: "http://example.com/x?y=1", ok: true},
		{text: "See https://example.com/post.", want: "https://example.com/post", ok: true},
		{text: "ftp://example.com/a"},
		{text: "hello world"},
		{text: ""},
	}
	for _, tc := range cases {
		got, ok := ExtractURL(tc.text)
		if got != tc.want || ok != tc.ok {
			t.Errorf("ExtractURL(%q) = %q, %v; want %q, %v", tc.text, got, ok, tc.want, tc.ok)
		}
	}
}

func TestFetchParsesOGImage(t *testing.T) {
	img := testPNG(t)
	mux := http.NewServeMux()
	mux.HandleFunc("/page", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<html><head><meta content="/images/cover.png?x=1&amp;y=2" property="og:image"></head></html>`)
	})
	mux.HandleFunc("/images/cover.png", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(img)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	got, err := Fetch(context.Background(), srv.URL+"/page", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, img) {
		t.Fatal("Fetch returned different image bytes")
	}
}

func TestFetchFallsBackToTwitterImage(t *testing.T) {
	img := testPNG(t)
	mux := http.NewServeMux()
	mux.HandleFunc("/page", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `<html><head><meta name='twitter:image' content='%s/cover.png'></head></html>`, "http://"+r.Host)
	})
	mux.HandleFunc("/cover.png", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(img)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	got, err := Fetch(context.Background(), srv.URL+"/page", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, img) {
		t.Fatal("Fetch returned different image bytes")
	}
}

func TestFetchWithoutImageFails(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><head><title>No image</title></head></html>`)
	}))
	defer srv.Close()

	if _, err := Fetch(context.Background(), srv.URL, nil); err == nil {
		t.Fatal("Fetch without og:image succeeded, want error")
	}
}

func TestFetchRejectsNonImage(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/page", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><head><meta property="og:image" content="/not-image"></head></html>`)
	})
	mux.HandleFunc("/not-image", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "plain text")
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	if _, err := Fetch(context.Background(), srv.URL+"/page", nil); err == nil {
		t.Fatal("Fetch with non-image content succeeded, want error")
	}
}

func testPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
