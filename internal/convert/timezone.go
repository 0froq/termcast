package convert

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var zoneAbbrev = map[string]string{
	"utc":  "UTC",
	"gmt":  "UTC",
	"pst":  "America/Los_Angeles",
	"pdt":  "America/Los_Angeles",
	"mst":  "America/Denver",
	"mdt":  "America/Denver",
	"cst":  "Asia/Shanghai",
	"cdt":  "America/Chicago",
	"est":  "America/New_York",
	"edt":  "America/New_York",
	"jst":  "Asia/Tokyo",
	"kst":  "Asia/Seoul",
	"hkt":  "Asia/Hong_Kong",
	"sgt":  "Asia/Singapore",
	"cet":  "Europe/Berlin",
	"cest": "Europe/Berlin",
	"bst":  "Europe/London",
	"ist":  "Asia/Kolkata",
	"aest": "Australia/Sydney",
	"aedt": "Australia/Sydney",
}

var (
	timeRe        = regexp.MustCompile(`(?i)^\s*(\d{1,2})(?::(\d{2}))?\s*(am|pm)?\s*([a-z][a-z0-9_]*/[a-z0-9_]+|[a-z]{2,5})(?:\s+(?:to|in)\s+([a-z][a-z0-9_]*/[a-z0-9_]+|[a-z]{2,5}))?\s*$`)
	daysUntilRe   = regexp.MustCompile(`(?i)^\s*days?\s+until\s+(\d{4})-(\d{1,2})-(\d{1,2})\s*$`)
	todayOffsetRe = regexp.MustCompile(`(?i)^\s*today\s*([+-])\s*(\d+)\s*(days?|weeks?|months?|years?)\s*$`)
)

// TimeDate handles timezone conversion (`3pm pst`, `3pm pst to cst`) and
// date arithmetic (`days until 2026-12-31`, `today + 3 weeks`).
func TimeDate(input string, now time.Time, local *time.Location) (Result, bool) {
	if local == nil {
		local = time.Local
	}
	s := strings.TrimSpace(input)
	if s == "" {
		return Result{}, false
	}
	if m := daysUntilRe.FindStringSubmatch(s); m != nil {
		return daysUntil(m, s, now, local)
	}
	if m := todayOffsetRe.FindStringSubmatch(s); m != nil {
		return todayOffset(m, s, now, local)
	}
	if res, ok := timeConversion(s, now, local); ok {
		return res, true
	}
	return Result{}, false
}

func daysUntil(m []string, input string, now time.Time, local *time.Location) (Result, bool) {
	y, _ := strconv.Atoi(m[1])
	mo, _ := strconv.Atoi(m[2])
	d, _ := strconv.Atoi(m[3])
	if mo < 1 || mo > 12 || d < 1 || d > 31 {
		return Result{}, false
	}
	target := time.Date(y, time.Month(mo), d, 0, 0, 0, 0, time.UTC)
	if target.Year() != y || int(target.Month()) != mo || target.Day() != d {
		return Result{}, false
	}
	nowLocal := now.In(local)
	today := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, time.UTC)
	days := int(target.Sub(today).Hours() / 24)
	dateText := fmt.Sprintf("%04d-%02d-%02d", y, mo, d)
	var title, copyText string
	if days >= 0 {
		title = fmt.Sprintf("%d days until %s", days, dateText)
		copyText = fmt.Sprintf("%d days", days)
	} else {
		title = fmt.Sprintf("%d days since %s", -days, dateText)
		copyText = fmt.Sprintf("%d days", -days)
	}
	preview := fmt.Sprintf("%s → %s\n%s", nowLocal.Format("2006-01-02"), dateText, title)
	return Result{Title: title, Preview: preview, CopyText: copyText}, true
}

func todayOffset(m []string, input string, now time.Time, local *time.Location) (Result, bool) {
	sign := 1
	if m[1] == "-" {
		sign = -1
	}
	n, err := strconv.Atoi(m[2])
	if err != nil || n < 0 {
		return Result{}, false
	}
	n *= sign
	nowLocal := now.In(local)
	base := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, local)
	unit := strings.ToLower(m[3])
	var target time.Time
	switch {
	case strings.HasPrefix(unit, "day"):
		target = base.AddDate(0, 0, n)
	case strings.HasPrefix(unit, "week"):
		target = base.AddDate(0, 0, 7*n)
	case strings.HasPrefix(unit, "month"):
		target = base.AddDate(0, n, 0)
	case strings.HasPrefix(unit, "year"):
		target = base.AddDate(n, 0, 0)
	default:
		return Result{}, false
	}
	title := fmt.Sprintf("%s (%s)", target.Format("2006-01-02"), target.Weekday().String())
	preview := fmt.Sprintf("%s = %s", strings.TrimSpace(input), title)
	return Result{Title: title, Preview: preview, CopyText: target.Format("2006-01-02")}, true
}

func timeConversion(input string, now time.Time, local *time.Location) (Result, bool) {
	m := timeRe.FindStringSubmatch(input)
	if m == nil {
		return Result{}, false
	}
	hour, _ := strconv.Atoi(m[1])
	minute := 0
	if m[2] != "" {
		minute, _ = strconv.Atoi(m[2])
	}
	if minute > 59 {
		return Result{}, false
	}
	ampm := strings.ToLower(m[3])
	if ampm != "" {
		if hour < 1 || hour > 12 {
			return Result{}, false
		}
		if ampm == "am" {
			if hour == 12 {
				hour = 0
			}
		} else if hour != 12 {
			hour += 12
		}
	} else if hour > 23 {
		return Result{}, false
	}
	srcLoc, ok := resolveZone(m[4], local)
	if !ok {
		return Result{}, false
	}
	targetLoc := local
	if m[5] != "" {
		targetLoc, ok = resolveZone(m[5], local)
		if !ok {
			return Result{}, false
		}
	}
	nowInSrc := now.In(srcLoc)
	src := time.Date(nowInSrc.Year(), nowInSrc.Month(), nowInSrc.Day(), hour, minute, 0, 0, srcLoc)
	dst := src.In(targetLoc)
	targetStr := dst.Format("2006-01-02 15:04 MST")
	title := fmt.Sprintf("%s = %s", strings.TrimSpace(input), targetStr)
	preview := fmt.Sprintf("source: %s (%s)\ntarget: %s (%s)",
		src.Format("2006-01-02 15:04 MST"), srcLoc.String(),
		dst.Format("2006-01-02 15:04 MST"), targetLoc.String())
	return Result{Title: title, Preview: preview, CopyText: targetStr}, true
}

func resolveZone(name string, local *time.Location) (*time.Location, bool) {
	n := strings.ToLower(strings.TrimSpace(name))
	if n == "local" {
		return local, true
	}
	if iana, ok := zoneAbbrev[n]; ok {
		loc, err := time.LoadLocation(iana)
		if err != nil {
			return nil, false
		}
		return loc, true
	}
	if strings.Contains(n, "/") {
		loc, err := time.LoadLocation(name)
		if err != nil {
			// Retry with lowercased common IANA spelling.
			loc, err = time.LoadLocation(canonicalIANA(n))
			if err != nil {
				return nil, false
			}
		}
		return loc, true
	}
	return nil, false
}

func canonicalIANA(lower string) string {
	parts := strings.Split(lower, "/")
	for i, p := range parts {
		words := strings.Split(p, "_")
		for j, w := range words {
			if w != "" {
				words[j] = strings.ToUpper(w[:1]) + w[1:]
			}
		}
		parts[i] = strings.Join(words, "_")
	}
	return strings.Join(parts, "/")
}
