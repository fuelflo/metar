package main

import (
	"fmt"
	"math"
	"strings"
)

func factors(r report) string {
	if r.Temp == nil {
		return ""
	}
	t := *r.Temp
	var values []string
	if r.Wind != nil && *r.Wind*1.852 > 5 && t < 10 {
		kmh := *r.Wind * 1.852
		wc := 13.2 + 0.6215*t + (0.3965*t-11.37)*math.Pow(kmh, 0.16)
		values = append(values, fmt.Sprintf("WC %.0f°C", wc))
	}
	if r.Dew != nil {
		d := *r.Dew
		rh := 100 * math.Pow((-0.1*t+d+112)/(0.9*t+112), 8)
		if t >= 27 && d >= 12 && rh >= 40 {
			values = append(values, fmt.Sprintf("HI %.0f°C", heatIndex(t, rh)))
		}
		values = append(values, fmt.Sprintf("RH %.0f%%", rh))
	}
	if len(values) == 0 {
		return ""
	}
	return " [" + strings.Join(values, " | ") + "]"
}

func heatIndex(celsius, rh float64) float64 {
	t := celsius*1.8 + 32
	f := -42.379 + 2.04901523*t + 10.14333127*rh - 0.22475541*t*rh -
		0.00683783*t*t - 0.05481717*rh*rh + 0.00122874*t*t*rh +
		0.00085282*t*rh*rh - 0.00000199*t*t*rh*rh
	return (f - 32) / 1.8
}
