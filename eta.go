package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Resolve once at startup so watch mode doesn't roll a passed ETA to tomorrow.
func parseETAs(value string, now time.Time) ([]time.Time, error) {
	now = now.UTC().Truncate(time.Minute)
	var times []time.Time
	for _, part := range strings.Split(value, ",") {
		clock := strings.TrimSuffix(strings.ToUpper(strings.TrimSpace(part)), "Z")
		layout := "1504"
		if strings.Contains(clock, ":") {
			layout = "15:04"
		}
		t, err := time.Parse(layout, clock)
		if err != nil || len(clock) != len(layout) {
			return nil, fmt.Errorf("expected UTC HHMM or HH:MM, e.g. 0930,1645")
		}
		at := time.Date(now.Year(), now.Month(), now.Day(), t.Hour(), t.Minute(), 0, 0, time.UTC)
		if at.Before(now) {
			at = at.AddDate(0, 0, 1)
		}
		times = append(times, at)
	}
	return times, nil
}

// TAF groups omit the month. Resolve DDHH[MM] near the forecast, allowing
// 24:00 as the end of the named day and rejecting impossible calendar dates.
func tafTime(code string, ref time.Time) time.Time {
	if len(code) != 4 && len(code) != 6 {
		return time.Time{}
	}
	day, e1 := strconv.Atoi(code[:2])
	hour, e2 := strconv.Atoi(code[2:4])
	minute := 0
	if len(code) == 6 {
		var err error
		minute, err = strconv.Atoi(code[4:])
		if err != nil {
			return time.Time{}
		}
	}
	if e1 != nil || e2 != nil || day < 1 || hour > 24 || minute > 59 || hour == 24 && minute != 0 {
		return time.Time{}
	}
	ref = ref.UTC()
	for offset := -1; offset <= 1; offset++ {
		date := time.Date(ref.Year(), ref.Month()+time.Month(offset), day, 0, 0, 0, 0, time.UTC)
		if date.Day() != day {
			continue
		}
		at := date.Add(time.Duration(hour*60+minute) * time.Minute)
		if at.Sub(ref).Abs() <= 72*time.Hour {
			return at
		}
	}
	return time.Time{}
}

type tafInterval struct{ start, end time.Time }

func tafPeriod(words []string, ref time.Time) tafInterval {
	for _, w := range words {
		if period.MatchString(w) {
			start := tafTime(w[:4], ref)
			if start.IsZero() {
				return tafInterval{}
			}
			return tafInterval{start, tafTime(w[5:], start)}
		}
	}
	return tafInterval{}
}

func (p tafInterval) matches(etas []time.Time) bool {
	if p.start.IsZero() || !p.end.After(p.start) {
		return false
	}
	for _, eta := range etas {
		if p.start.Before(eta.Add(time.Hour)) && p.end.After(eta.Add(-time.Hour)) {
			return true
		}
	}
	return false
}

// Base and FM conditions prevail until superseded. During BECMG both the
// previous and incoming conditions can apply. TEMPO/PROB are overlays.
func tafIntervals(lines []string, now time.Time) []tafInterval {
	spans := make([]tafInterval, len(lines))
	base := strings.Fields(lines[0])
	for _, w := range base {
		if w == "NIL" || strings.TrimSuffix(w, "=") == "CNL" {
			return spans
		}
	}
	validity := tafPeriod(base, now)
	if validity.start.IsZero() || !validity.end.After(validity.start) {
		return spans
	}
	spans[0] = validity
	prevailing := 0
	for i := 1; i < len(lines); i++ {
		words := strings.Fields(lines[i])
		if len(words) == 0 || words[0] == "RMK" {
			break
		}
		if strings.HasPrefix(words[0], "FM") {
			start := tafTime(words[0][2:], validity.start)
			if start.Before(spans[prevailing].start) || !start.Before(validity.end) {
				continue
			}
			spans[prevailing].end = start
			spans[i] = tafInterval{start, validity.end}
			prevailing = i
			continue
		}
		p := tafPeriod(words, validity.start)
		if p.start.Before(validity.start) || !p.end.After(p.start) || p.end.After(validity.end) {
			continue
		}
		spans[i] = p
		if words[0] == "BECMG" {
			spans[prevailing].end = p.end
			spans[i].end = validity.end
			prevailing = i
		}
	}
	return spans
}

// Light blue-gray background with dark, high-contrast foreground colors.
const etaBackground = "\x1b[48;2;207;221;235;38;2;24;38;55m"

func colorTAF(text, id string, etas []time.Time, now time.Time) string {
	if len(etas) == 0 {
		return colorReport(text, id)
	}
	lines := strings.Split(text, "\n")
	spans := tafIntervals(lines, now)
	for i, line := range lines {
		if !spans[i].matches(etas) {
			lines[i] = colorReport(line, id)
			continue
		}
		body := strings.TrimLeft(line, " ")
		colored := tokens.ReplaceAllStringFunc(body, func(w string) string {
			code := tokenColor(strings.TrimSuffix(w, "="), id)
			switch code {
			case "31":
				code = "1;38;2;161;14;32"
			case "33":
				code = "1;38;2;128;78;0"
			case "94":
				code = "38;2;22;74;145"
			case "90":
				code = "38;2;69;82;102"
			case "32":
				code = "38;2;0;97;50"
			case "1;35", "35":
				code = "1;38;2;112;39;133"
			case "1;36":
				code = "1;38;2;0;87;105"
			default:
				return w
			}
			return "\x1b[" + code + "m" + w + "\x1b[22;38;2;24;38;55m"
		})
		lines[i] = line[:len(line)-len(body)] + etaBackground + colored + "\x1b[0m"
	}
	return strings.Join(lines, "\n")
}
