package convert

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

type unitDef struct {
	dim    string
	toBase float64
}

var unitDefs = map[string]unitDef{
	"cm": {"length", 0.01},
	"in": {"length", 0.0254},
	"m":  {"length", 1},
	"ft": {"length", 0.3048},
	"km": {"length", 1000},
	"mi": {"length", 1609.344},
	"kg": {"mass", 1},
	"lb": {"mass", 0.45359237},
	"g":  {"mass", 0.001},
	"oz": {"mass", 0.028349523125},
	"c":  {"temp", 1},
	"f":  {"temp", 1},
}

var unitAliases = map[string]string{
	"cm": "cm", "centimeter": "cm", "centimeters": "cm", "centimetre": "cm", "centimetres": "cm",
	"in": "in", "inch": "in", "inches": "in",
	"m": "m", "meter": "m", "meters": "m", "metre": "m", "metres": "m",
	"ft": "ft", "foot": "ft", "feet": "ft",
	"km": "km", "kilometer": "km", "kilometers": "km", "kilometre": "km",
	"mi": "mi", "mile": "mi", "miles": "mi",
	"kg": "kg", "kilogram": "kg", "kilograms": "kg",
	"lb": "lb", "lbs": "lb", "pound": "lb", "pounds": "lb",
	"g": "g", "gram": "g", "grams": "g",
	"oz": "oz", "ounce": "oz", "ounces": "oz",
	"c": "c", "celsius": "c", "°c": "c", "℃": "c",
	"f": "f", "fahrenheit": "f", "°f": "f", "℉": "f",
}

var unitOrder = map[string][]string{
	"length": {"cm", "in", "m", "ft", "km", "mi"},
	"mass":   {"kg", "lb", "g", "oz"},
	"temp":   {"c", "f"},
}

var pairTarget = map[string]string{
	"cm": "in", "in": "cm", "m": "ft", "ft": "m", "km": "mi", "mi": "km",
	"kg": "lb", "lb": "kg", "g": "oz", "oz": "g",
	"c": "f", "f": "c",
}

var (
	explicitUnit = regexp.MustCompile(`(?i)^\s*([+-]?(?:\d+(?:\.\d+)?|\.\d+))\s*([a-z°℃℉]+)\s+(?:to|in)\s+([a-z°℃℉]+)\s*$`)
	simpleUnit   = regexp.MustCompile(`(?i)^\s*([+-]?(?:\d+(?:\.\d+)?|\.\d+))\s*([a-z°℃℉]+)\s*$`)
)

func resolveUnit(raw string) (string, unitDef, bool) {
	key, ok := unitAliases[strings.ToLower(strings.TrimSpace(raw))]
	if !ok {
		return "", unitDef{}, false
	}
	def, ok := unitDefs[key]
	return key, def, ok
}

// Units parses `<amount><unit>` (or an explicit `<amount> <unit> to <unit>`)
// and returns the paired conversion first, followed by other common units of
// the same dimension. Explicit targets return only that conversion.
func Units(input string) []Result {
	s := strings.TrimSpace(input)
	if m := explicitUnit.FindStringSubmatch(s); m != nil {
		amount, err := strconv.ParseFloat(m[1], 64)
		if err != nil || math.IsNaN(amount) || math.IsInf(amount, 0) {
			return nil
		}
		srcKey, srcDef, ok := resolveUnit(m[2])
		if !ok {
			return nil
		}
		dstKey, dstDef, ok := resolveUnit(m[3])
		if !ok || dstDef.dim != srcDef.dim || dstKey == srcKey {
			return nil
		}
		return []Result{unitResult(amount, srcKey, dstKey, srcDef, dstDef)}
	}

	m := simpleUnit.FindStringSubmatch(s)
	if m == nil {
		return nil
	}
	amount, err := strconv.ParseFloat(m[1], 64)
	if err != nil || math.IsNaN(amount) || math.IsInf(amount, 0) {
		return nil
	}
	srcKey, srcDef, ok := resolveUnit(m[2])
	if !ok {
		return nil
	}
	pair, ok := pairTarget[srcKey]
	if !ok {
		return nil
	}
	targets := []string{pair}
	for _, u := range unitOrder[srcDef.dim] {
		if u != srcKey && u != pair {
			targets = append(targets, u)
		}
	}
	out := make([]Result, 0, len(targets))
	for _, dstKey := range targets {
		dstDef := unitDefs[dstKey]
		out = append(out, unitResult(amount, srcKey, dstKey, srcDef, dstDef))
	}
	return out
}

func unitResult(amount float64, srcKey, dstKey string, srcDef, dstDef unitDef) Result {
	var converted float64
	if srcDef.dim == "temp" {
		celsius := amount
		if srcKey == "f" {
			celsius = (amount - 32) * 5 / 9
		}
		if dstKey == "f" {
			converted = celsius*9/5 + 32
		} else {
			converted = celsius
		}
	} else {
		base := amount * srcDef.toBase
		converted = base / dstDef.toBase
	}
	amountStr := trimFloat(amount)
	valueStr := formatUnitValue(converted)
	title := fmt.Sprintf("%s %s = %s %s", amountStr, srcKey, valueStr, dstKey)
	return Result{
		Title:    title,
		Preview:  title,
		CopyText: fmt.Sprintf("%s %s", valueStr, dstKey),
	}
}

func formatUnitValue(v float64) string {
	if v == 0 {
		return "0"
	}
	abs := math.Abs(v)
	decimals := 2
	if abs < 0.01 {
		decimals = int(math.Ceil(-math.Log10(abs))) + 1
		if decimals < 2 {
			decimals = 2
		}
		if decimals > 10 {
			decimals = 10
		}
	}
	factor := math.Pow10(decimals)
	rounded := math.Round(v*factor) / factor
	if rounded == 0 {
		return "0"
	}
	s := strconv.FormatFloat(rounded, 'f', decimals, 64)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	if s == "-0" || s == "" {
		return "0"
	}
	return s
}
