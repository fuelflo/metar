package main

import (
	"strings"
	"testing"
	"time"
)

func TestWarningColors(t *testing.T) {
	for w, want := range map[string]string{
		"00000KT": "94", "18019KT": "94", "18020KT": "33", "18030KT": "31",
		"VRB03G20KT": "33", "18015G29KT": "33", "18015G30KT": "31", "240100KT": "31",
		"17011MPS": "33", "24010G16MPS": "31", "24038KMH": "33", "24056KMH": "31",
		"10/07": "", "10/08": "33", "10/09": "31", "00/00": "31", "M01/M03": "33",
		"M10/M11": "31", "01/M01": "33", "00///": "", "10/": "", "2812/2918": "90",
	} {
		if got := tokenColor(w, "KJFK"); got != want {
			t.Errorf("%s: got %q, want %q", w, got, want)
		}
	}
}

func TestRemarksAndCompact(t *testing.T) {
	const tail = "RMK AO2 24040KT TEMPO 00/00 +TSRA"
	r := report{ID: "KJFK", Raw: "KJFK 281450Z 24012G32KT 10SM CLR 01/00 A2992 " + tail}
	for _, text := range []string{observation(r, options{color: true}, time.Time{}), colorReport(formatTAF("TAF KJFK 24012G32KT "+tail), r.ID)} {
		if !strings.HasSuffix(text, paint(true, "90", tail)) || !strings.Contains(text, paint(true, "31", "24012G32KT")) {
			t.Error(text)
		}
	}
	colored := compactRow(r, true)
	for _, w := range []string{"24012G32KT", "01/00"} {
		if !strings.Contains(colored, paint(true, "31", w)) {
			t.Error(colored)
		}
		colored = strings.ReplaceAll(colored, paint(true, "31", w), w)
	}
	if colored != compactRow(r, false) {
		t.Errorf("column alignment changed: %q", colored)
	}
}
