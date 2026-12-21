package rates

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// DefaultURL is Frankfurter's public ECB reference-rate endpoint (no API key).
const DefaultURL = "https://api.frankfurter.dev/v1/latest?base=USD"

// Fetcher refreshes exchange rates. All fields are optional for production
// defaults; tests inject Fetch, Now and Save.
type Fetcher struct {
	URL   string
	Fetch func(ctx context.Context, url string) ([]byte, error)
	Now   func() time.Time
	Save  func(rates map[string]float64, fetchedAt time.Time) error
}

func (f Fetcher) url() string {
	if f.URL != "" {
		return f.URL
	}
	return DefaultURL
}

// Parse decodes a Frankfurter response and normalizes it to units per USD,
// always including USD=1.
func Parse(data []byte) (map[string]float64, error) {
	var payload struct {
		Base  string             `json:"base"`
		Rates map[string]float64 `json:"rates"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, fmt.Errorf("rates: %w", err)
	}
	if len(payload.Rates) == 0 {
		return nil, errors.New("rates: empty response")
	}
	base := strings.ToUpper(strings.TrimSpace(payload.Base))
	if base == "" {
		base = "USD"
	}
	out := make(map[string]float64, len(payload.Rates)+1)
	for code, rate := range payload.Rates {
		code = strings.ToUpper(strings.TrimSpace(code))
		if code == "" || rate <= 0 {
			continue
		}
		out[code] = rate
	}
	if base == "USD" {
		out["USD"] = 1
		return out, nil
	}
	usdRate, ok := out["USD"]
	if !ok || usdRate <= 0 {
		return nil, fmt.Errorf("rates: base %s response has no USD rate", base)
	}
	for code, rate := range out {
		out[code] = rate / usdRate
	}
	out["USD"] = 1
	return out, nil
}

// DefaultFetch performs an HTTP GET with a timeout and a small body cap.
func DefaultFetch(ctx context.Context, url string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "termcast/1")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("rates: http %s", resp.Status)
	}
	return body, nil
}

// Refresh fetches, parses and (when Save is set) persists the rate table.
func (f Fetcher) Refresh(ctx context.Context) (map[string]float64, time.Time, error) {
	fetch := f.Fetch
	if fetch == nil {
		fetch = DefaultFetch
	}
	data, err := fetch(ctx, f.url())
	if err != nil {
		return nil, time.Time{}, err
	}
	parsed, err := Parse(data)
	if err != nil {
		return nil, time.Time{}, err
	}
	now := time.Now()
	if f.Now != nil {
		now = f.Now()
	}
	if f.Save != nil {
		if err := f.Save(parsed, now); err != nil {
			return nil, time.Time{}, err
		}
	}
	return parsed, now, nil
}
