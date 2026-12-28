package main

import (
	"bytes"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestParseETAs(t *testing.T) {
	now := time.Date(2026, 12, 31, 23, 30, 20, 0, time.UTC)
	times, err := parseETAs("2345,00:15Z,2330,2329", now)
	if err != nil || len(times) != 4 {
		t.Fatal(times, err)
	}
	for i, mins := range []int{15, 45, 0, 1439} {
		if !times[i].Equal(now.Truncate(time.Minute).Add(time.Duration(mins) * time.Minute)) {
			t.Error(times[i])
		}
	}
	for _, bad := range []string{"", "2400", "12:60", "0900,", "MUC:0900", "-100", "9:00"} {
		if _, err := parseETAs(bad, now); err == nil {
			t.Error(bad)
		}
	}
}

func TestTAFWindows(t *testing.T) {
	now := time.Date(2026, 12, 31, 18, 0, 0, 0, time.UTC)
	text := formatTAF("TAF KJFK 311700Z 3118/0118 21010KT TEMPO 3122/3124 RA BECMG 3123/0101 23020KT PROB30 TEMPO 0103/0105 BR FM010630 24030KT RMK TEST")
	strip := regexp.MustCompile(`\x1b\[[0-9;]+m`)
	for input, want := range map[string]string{"2100": "0", "0000": "012", "0400": "23", "0630": "24", "0800": "4", "2230,0800": "0124"} {
		etas, err := parseETAs(input, now)
		if err != nil {
			t.Fatal(err)
		}
		output := colorTAF(text, "KJFK", etas, now)
		if strip.ReplaceAllString(output, "") != text {
			t.Fatal("TAF text changed")
		}
		for i, line := range strings.Split(output, "\n") {
			if strings.Contains(line, etaBackground) != strings.ContainsRune(want, '0'+rune(i)) {
				t.Errorf("%s line %d: %q", input, i, line)
			}
		}
	}
	for _, bad := range []string{"TAF KJFK NIL", "TAF KJFK 3212/3312 21020KT", "TAF KJFK 3118/0118 CNL"} {
		if strings.Contains(colorTAF(bad, "KJFK", []time.Time{now}, now), etaBackground) {
			t.Error(bad)
		}
	}
}

func TestSharedTAFHighlight(t *testing.T) {
	now := time.Date(2028, 2, 29, 21, 0, 0, 0, time.UTC)
	etas, _ := parseETAs("0030,0400", now)
	ids := []string{"EDDM", "EGLL"}
	var rows []report
	for _, id := range ids {
		rows = append(rows, report{ID: id, TAF: "TAF " + id + " 292000Z 2921/0103 21010KT TEMPO 0100/0102 BR"})
	}
	for _, color := range []bool{true, false} {
		var buf bytes.Buffer
		err := display(&buf, &buf, ids, nil, rows, options{tafOnly: true, color: color, etas: etas}, now)
		if err != nil || color && strings.Count(buf.String(), etaBackground) != 4 || !color && strings.Contains(buf.String(), "\x1b") {
			t.Fatal(buf.String(), err)
		}
	}
}
