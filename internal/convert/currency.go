package convert

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Result is a converter candidate ready for display and copying in the TUI.
type Result struct {
	Title    string
	Preview  string
	CopyText string
}

var (
	explicitCurrency = regexp.MustCompile(`(?i)^\s*([+-]?(?:\d+(?:\.\d+)?|\.\d+))\s*([a-z]{3}|[$€£¥])\s+(?:to|in)\s+([a-z]{3}|[$€£¥])\s*$`)
	prefixSymbol     = regexp.MustCompile(`^\s*([$€£¥])\s*([+-]?(?:\d+(?:\.\d+)?|\.\d+))\s*$`)
	suffixSymbol     = regexp.MustCompile(`^\s*([+-]?(?:\d+(?:\.\d+)?|\.\d+))\s*([$€£¥])\s*$`)
	suffixCode       = regexp.MustCompile(`(?i)^\s*([+-]?(?:\d+(?:\.\d+)?|\.\d+))\s*([a-z]{3})\s*$`)
	prefixCode       = regexp.MustCompile(`(?i)^\s*([a-z]{3})\s*([+-]?(?:\d+(?:\.\d+)?|\.\d+))\s*$`)
)

func currencyCode(tok string) string {
	switch tok {
	case "$":
		return "USD"
	case "€":
		return "EUR"
	case "£":
		return "GBP"
	case "¥":
		return "CNY"
	}
	return strings.ToUpper(tok)
}

// Currency parses an amount with a currency code or symbol and converts it
// using the cached rate table (units per USD). Without an explicit `to`
// target: primary converts to secondary, everything else converts to primary.
func Currency(input, primary, secondary string, table map[string]float64, fetchedAt time.Time) (Result, bool) {
	primary = strings.ToUpper(primary)
	secondary = strings.ToUpper(secondary)
	s := strings.TrimSpace(input)

	var amount float64
	var from, to string
	explicit := false

	parseAmount := func(raw string) (float64, bool) {
		v, err := strconv.ParseFloat(raw, 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, false
		}
		return v, true
	}

	if m := explicitCurrency.FindStringSubmatch(s); m != nil {
		v, ok := parseAmount(m[1])
		if !ok {
			return Result{}, false
		}
		amount, from, to = v, currencyCode(strings.ToUpper(m[2])), currencyCode(strings.ToUpper(m[3]))
		if len(m[2]) == 3 {
			from = strings.ToUpper(m[2])
		}
		if len(m[3]) == 3 {
			to = strings.ToUpper(m[3])
		}
		explicit = true
	} else if m := prefixSymbol.FindStringSubmatch(s); m != nil {
		v, ok := parseAmount(m[2])
		if !ok {
			return Result{}, false
		}
		amount, from = v, currencyCode(m[1])
	} else if m := suffixSymbol.FindStringSubmatch(s); m != nil {
		v, ok := parseAmount(m[1])
		if !ok {
			return Result{}, false
		}
		amount, from = v, currencyCode(m[2])
	} else if m := suffixCode.FindStringSubmatch(s); m != nil {
		v, ok := parseAmount(m[1])
		if !ok {
			return Result{}, false
		}
		amount, from = v, strings.ToUpper(m[2])
	} else if m := prefixCode.FindStringSubmatch(s); m != nil {
		v, ok := parseAmount(m[2])
		if !ok {
			return Result{}, false
		}
		amount, from = v, strings.ToUpper(m[1])
	} else {
		return Result{}, false
	}

	if from == "" || len(table) == 0 {
		return Result{}, false
	}
	if !explicit {
		if from == primary {
			to = secondary
		} else {
			to = primary
		}
	}
	if to == "" {
		return Result{}, false
	}
	fromRate, okFrom := table[from]
	toRate, okTo := table[to]
	if !okFrom || !okTo || fromRate <= 0 || toRate <= 0 {
		return Result{}, false
	}
	value := amount * toRate / fromRate
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return Result{}, false
	}

	amountStr := trimFloat(amount)
	valueStr := formatMoney(value)
	title := fmt.Sprintf("%s %s = %s %s", amountStr, from, valueStr, to)
	copyText := fmt.Sprintf("%s %s", valueStr, to)

	rate := toRate / fromRate
	line2 := fmt.Sprintf("1 %s = %s %s", from, formatRate(rate), to)
	if !fetchedAt.IsZero() {
		line2 += " · updated " + fetchedAt.Format("2006-01-02 15:04")
	}
	preview := title + "\n" + line2
	return Result{Title: title, Preview: preview, CopyText: copyText}, true
}

func trimFloat(v float64) string {
	if v == 0 {
		return "0"
	}
	s := strconv.FormatFloat(v, 'f', -1, 64)
	if s == "-0" {
		return "0"
	}
	return s
}

func formatMoney(v float64) string {
	rounded := math.Round(v*100) / 100
	if rounded == 0 {
		rounded = 0
	}
	return strconv.FormatFloat(rounded, 'f', 2, 64)
}

func formatRate(v float64) string {
	rounded := math.Round(v*1e4) / 1e4
	return trimFloat(rounded)
}
