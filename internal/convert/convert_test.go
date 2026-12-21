package convert

import (
	"strings"
	"testing"
	"time"
)

var fetchedAt = time.Date(2026, 12, 20, 12, 0, 0, 0, time.Local)

var testRates = map[string]float64{
	"USD": 1,
	"CNY": 7.1,
	"JPY": 150,
	"EUR": 0.9,
}

func TestCurrencyConversions(t *testing.T) {
	cases := []struct {
		in         string
		title      string
		copyText   string
		wantOK     bool
		checkLine2 string
	}{
		{"100usd", "100 USD = 710.00 CNY", "710.00 CNY", true, "1 USD = 7.1 CNY · updated 2026-12-20 12:00"},
		{"100 USD", "100 USD = 710.00 CNY", "710.00 CNY", true, ""},
		{"710cny", "710 CNY = 100.00 USD", "100.00 USD", true, ""},
		{"300jpy", "300 JPY = 2.00 USD", "2.00 USD", true, ""},
		{"3usd to jpy", "3 USD = 450.00 JPY", "450.00 JPY", true, ""},
		{"3eur to cny", "3 EUR = 23.67 CNY", "23.67 CNY", true, ""},
		{"$100", "100 USD = 710.00 CNY", "710.00 CNY", true, ""},
		{"€100", "100 EUR = 111.11 USD", "111.11 USD", true, ""},
		{"3usd to xyz", "", "", false, ""},
		{"100", "", "", false, ""},
		{"hello", "", "", false, ""},
	}
	for _, tc := range cases {
		got, ok := Currency(tc.in, "USD", "CNY", testRates, fetchedAt)
		if ok != tc.wantOK || got.Title != tc.title || got.CopyText != tc.copyText {
			t.Errorf("Currency(%q) = %+v, %v; want %q, %q, %v", tc.in, got, ok, tc.title, tc.copyText, tc.wantOK)
		}
		if tc.checkLine2 != "" && !strings.Contains(got.Preview, tc.checkLine2) {
			t.Errorf("Currency(%q) preview = %q, want it to contain %q", tc.in, got.Preview, tc.checkLine2)
		}
	}

	if _, ok := Currency("100usd", "USD", "CNY", nil, fetchedAt); ok {
		t.Error("Currency with nil rates should not resolve")
	}
	if _, ok := Currency("100usd", "USD", "CNY", map[string]float64{"USD": 1}, fetchedAt); ok {
		t.Error("Currency missing target rate should not resolve")
	}
}

func TestUnitConversions(t *testing.T) {
	got := Units("3cm")
	if len(got) != 5 {
		t.Fatalf("Units(3cm) count = %d, want 5 (%+v)", len(got), got)
	}
	if got[0].Title != "3 cm = 1.18 in" || got[0].CopyText != "1.18 in" {
		t.Errorf("Units(3cm)[0] = %+v, want 3 cm = 1.18 in", got[0])
	}
	if got[1].Title != "3 cm = 0.03 m" {
		t.Errorf("Units(3cm)[1] = %+v, want 3 cm = 0.03 m", got[1])
	}

	single := Units("1 m to ft")
	if len(single) != 1 || single[0].Title != "1 m = 3.28 ft" || single[0].CopyText != "3.28 ft" {
		t.Errorf("Units(1 m to ft) = %+v", single)
	}

	temp := Units("100 c to f")
	if len(temp) != 1 || temp[0].Title != "100 c = 212 f" || temp[0].CopyText != "212 f" {
		t.Errorf("Units(100 c to f) = %+v", temp)
	}
	zero := Units("0c")
	if len(zero) != 1 || zero[0].Title != "0 c = 32 f" {
		t.Errorf("Units(0c) = %+v", zero)
	}

	mass := Units("2 kg")
	if len(mass) != 3 || mass[0].Title != "2 kg = 4.41 lb" {
		t.Errorf("Units(2 kg) = %+v, want paired lb first and 3 results", mass)
	}
	miles := Units("5 mi to km")
	if len(miles) != 1 || miles[0].Title != "5 mi = 8.05 km" {
		t.Errorf("Units(5 mi to km) = %+v", miles)
	}
	inches := Units("1in")
	if len(inches) == 0 || inches[0].Title != "1 in = 2.54 cm" {
		t.Errorf("Units(1in) = %+v", inches)
	}

	for _, bad := range []string{"3cm to kg", "hello", "3", "3xm", "1 m to m"} {
		if r := Units(bad); len(r) != 0 {
			t.Errorf("Units(%q) = %+v, want none", bad, r)
		}
	}
}

func TestTimeDate(t *testing.T) {
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		in       string
		title    string
		copyText string
	}{
		{"days until 2026-12-31", "10 days until 2026-12-31", "10 days"},
		{"days until 2026-12-21", "0 days until 2026-12-21", "0 days"},
		{"today + 3 weeks", "2027-01-11 (Monday)", "2027-01-11"},
		{"today - 1 month", "2026-11-21 (Saturday)", "2026-11-21"},
		{"3pm pst", "3pm pst = 2026-12-21 23:00 UTC", "2026-12-21 23:00 UTC"},
		{"3pm pst to cst", "3pm pst to cst = 2026-12-22 07:00 CST", "2026-12-22 07:00 CST"},
		{"15:30 est to utc", "15:30 est to utc = 2026-12-21 20:30 UTC", "2026-12-21 20:30 UTC"},
		{"12am utc to utc", "12am utc to utc = 2026-12-21 00:00 UTC", "2026-12-21 00:00 UTC"},
	}
	for _, tc := range cases {
		got, ok := TimeDate(tc.in, now, time.UTC)
		if !ok || got.Title != tc.title || got.CopyText != tc.copyText {
			t.Errorf("TimeDate(%q) = %+v, %v; want %q, %q", tc.in, got, ok, tc.title, tc.copyText)
		}
		if ok && got.Preview == "" {
			t.Errorf("TimeDate(%q) preview is empty", tc.in)
		}
	}

	cst := time.FixedZone("CST", 8*3600)
	got, ok := TimeDate("3pm pst", now, cst)
	if !ok || got.Title != "3pm pst = 2026-12-22 07:00 CST" {
		t.Errorf("TimeDate local CST = %+v, %v", got, ok)
	}

	for _, bad := range []string{"3pm nope", "25:00 pst", "days until nope", "today + 3 fortnights", "hello", "15:9 pst"} {
		if r, ok := TimeDate(bad, now, time.UTC); ok {
			t.Errorf("TimeDate(%q) = %+v, want no result", bad, r)
		}
	}
}
