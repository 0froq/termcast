package rates

import (
	"context"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const fixture = `{"amount":1.0,"base":"USD","date":"2026-12-20","rates":{"CNY":7.1,"JPY":150,"EUR":0.9}}`

func TestParse(t *testing.T) {
	rates, err := Parse([]byte(fixture))
	if err != nil {
		t.Fatal(err)
	}
	if rates["USD"] != 1 {
		t.Errorf("USD = %v, want 1", rates["USD"])
	}
	if rates["CNY"] != 7.1 || rates["JPY"] != 150 || rates["EUR"] != 0.9 {
		t.Errorf("rates = %v", rates)
	}

	eurBase := `{"amount":1.0,"base":"EUR","rates":{"USD":1.1,"CNY":7.81}}`
	rates, err = Parse([]byte(eurBase))
	if err != nil {
		t.Fatal(err)
	}
	if rates["USD"] != 1 {
		t.Errorf("normalized USD = %v, want 1", rates["USD"])
	}
	if math.Abs(rates["CNY"]-7.1) > 1e-9 {
		t.Errorf("normalized CNY = %v, want 7.1", rates["CNY"])
	}

	if _, err := Parse([]byte("not json")); err == nil {
		t.Error("Parse bad json: expected error")
	}
	if _, err := Parse([]byte(`{"base":"USD","rates":{}}`)); err == nil {
		t.Error("Parse empty rates: expected error")
	}
}

func TestRefreshUsesFetchAndSave(t *testing.T) {
	now := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	var gotURL string
	var saved map[string]float64
	var savedAt time.Time
	f := Fetcher{
		URL: "https://example.test/latest",
		Fetch: func(ctx context.Context, url string) ([]byte, error) {
			gotURL = url
			return []byte(fixture), nil
		},
		Now: func() time.Time { return now },
		Save: func(r map[string]float64, at time.Time) error {
			saved = r
			savedAt = at
			return nil
		},
	}
	got, at, err := f.Refresh(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if gotURL != "https://example.test/latest" {
		t.Errorf("fetch URL = %q", gotURL)
	}
	if !at.Equal(now) || !savedAt.Equal(now) {
		t.Errorf("times = %v / %v, want %v", at, savedAt, now)
	}
	if got["CNY"] != 7.1 || saved["CNY"] != 7.1 {
		t.Errorf("rates = %v, saved = %v", got, saved)
	}

	f.Fetch = func(ctx context.Context, url string) ([]byte, error) { return nil, errors.New("offline") }
	if _, _, err := f.Refresh(context.Background()); err == nil {
		t.Error("Refresh fetch failure: expected error")
	}
	f.Fetch = func(ctx context.Context, url string) ([]byte, error) { return []byte(fixture), nil }
	f.Save = func(r map[string]float64, at time.Time) error { return errors.New("disk full") }
	if _, _, err := f.Refresh(context.Background()); err == nil {
		t.Error("Refresh save failure: expected error")
	}
}

func TestDefaultFetch(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(fixture))
	}))
	defer srv.Close()

	body, err := DefaultFetch(context.Background(), srv.URL+"/v1/latest?base=USD")
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != fixture || gotPath != "/v1/latest" {
		t.Errorf("DefaultFetch body=%q path=%q", string(body), gotPath)
	}

	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusInternalServerError)
	}))
	defer bad.Close()
	if _, err := DefaultFetch(context.Background(), bad.URL); err == nil {
		t.Error("DefaultFetch non-200: expected error")
	}
}

func TestDefaultURL(t *testing.T) {
	f := Fetcher{}
	if f.url() != DefaultURL {
		t.Errorf("default url = %q, want %q", f.url(), DefaultURL)
	}
	if DefaultURL == "" {
		t.Error("DefaultURL is empty")
	}
}
