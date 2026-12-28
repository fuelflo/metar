package main

import (
	"math"
	"testing"
)

func TestFactors(t *testing.T) {
	zero, cold, mild, dew, wind := 0., 8., 18., 6., 18.
	for _, tc := range []struct {
		r    report
		want string
	}{
		{report{}, ""},
		{report{Temp: &cold, Wind: &wind, Dew: &dew}, " [WC 4°C | RH 87%]"},
		{report{Temp: &cold, Wind: &wind}, " [WC 4°C]"},
		{report{Temp: &zero, Dew: &zero}, " [RH 100%]"},
		{report{Temp: &mild, Dew: &mild, Wind: &wind}, " [RH 100%]"},
	} {
		if got := factors(tc.r); got != tc.want {
			t.Errorf("got %q, want %q", got, tc.want)
		}
	}
	if got := heatIndex(30, 70); math.Abs(got-35.04) > 0.1 {
		t.Errorf("heat index: %f", got)
	}
}
