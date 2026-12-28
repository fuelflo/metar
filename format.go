package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func useColor(disabled bool) bool {
	_, no := os.LookupEnv("NO_COLOR")
	st, err := os.Stdout.Stat()
	return !disabled && !no && os.Getenv("TERM") != "dumb" && err == nil && st.Mode()&os.ModeCharDevice != 0
}

func paint(enabled bool, code, text string) string {
	if !enabled || code == "" || text == "" {
		return text
	}
	return "\033[" + code + "m" + text + "\033[0m"
}

var (
	change   = regexp.MustCompile(`^(BECMG|TEMPO|PROB[0-9]{2}|FM[0-9]{6})$`)
	stamp    = regexp.MustCompile(`^[0-9]{6}Z$`)
	period   = regexp.MustCompile(`^[0-9]{4}/[0-9]{4}$`)
	extreme  = regexp.MustCompile(`^T[XN]M?[0-9]{2}/[0-9]{4}Z$`)
	wind     = regexp.MustCompile(`^([0-9]{3}|VRB)[0-9]{2,3}(G[0-9]{2,3})?(KT|MPS|KMH)$`)
	vis      = regexp.MustCompile(`^([0-9]{4}|[PM]?[0-9]+(/[0-9]+)?SM)$`)
	cloud    = regexp.MustCompile(`^((FEW|SCT|BKN|OVC|VV)([0-9]{3}|///)(CB|TCU)?|NSC|NCD|CLR|SKC)$`)
	temp     = regexp.MustCompile(`^M?[0-9]{2}/(M?[0-9]{2}|//)?$`)
	pressure = regexp.MustCompile(`^[QA][0-9]{4}$`)
	severe   = regexp.MustCompile(`^([-+]?(VC)?TS|\+(SH|RA|SN|DZ|GR|GS|PL|FZ))`)
	tokens   = regexp.MustCompile(`\S+`)
)

func formatTAF(raw string) string {
	words := strings.Fields(raw)
	var b strings.Builder
	for i, w := range words {
		if i > 0 {
			if change.MatchString(w) && !(w == "TEMPO" && strings.HasPrefix(words[i-1], "PROB")) {
				b.WriteString("\n    ")
			} else {
				b.WriteByte(' ')
			}
		}
		b.WriteString(w)
	}
	return b.String()
}

func tokenColor(w, id string) string {
	switch {
	case w == id:
		return "1;36"
	case change.MatchString(w):
		return "1;35"
	case stamp.MatchString(w), period.MatchString(w):
		return "90"
	case wind.MatchString(w):
		return "94"
	case w == "CAVOK":
		return "32"
	case severe.MatchString(w):
		return "31"
	case temp.MatchString(w), extreme.MatchString(w):
		return "33"
	case pressure.MatchString(w):
		return "35"
	case vis.MatchString(w):
		metres, _ := strconv.Atoi(w)
		if strings.HasSuffix(w, "SM") {
			if strings.HasPrefix(w, "P") {
				return ""
			}
			miles, _, _ := strings.Cut(strings.TrimLeft(strings.TrimSuffix(w, "SM"), "M"), "/")
			n, _ := strconv.Atoi(miles)
			metres = n * 1609
			if strings.Contains(w, "/") {
				metres = 0
			}
		}
		if metres < 1500 {
			return "31"
		}
		if metres < 5000 {
			return "33"
		}
	}
	return ""
}

func observation(r report, o options, now time.Time) string {
	text := r.Raw
	if o.color {
		text = tokens.ReplaceAllStringFunc(text, func(w string) string { return paint(true, tokenColor(w, r.ID), w) })
	}
	text += paint(o.color, "90", factors(r))
	if o.age && r.Time > 0 {
		minutes := max(0, (now.Unix()-r.Time)/60)
		code := "90"
		if minutes >= 90 {
			code = "33"
		}
		text += paint(o.color, code, fmt.Sprintf(" [%d min]", minutes))
	}
	return text
}

func compactRow(r report) string {
	fields := []string{r.ID, "-", "-", "-", "-", "-", "-"}
	words := strings.Fields(r.Raw)
	for i, w := range words {
		if w == "RMK" || w == "NOSIG" || change.MatchString(w) {
			break
		}
		switch {
		case stamp.MatchString(w):
			fields[1] = w[2:]
		case wind.MatchString(w):
			fields[2] = w
		case w == "CAVOK":
			fields[3], fields[4] = "9999", w
		case vis.MatchString(w) && fields[3] == "-":
			fields[3] = w
			if i > 0 && strings.Contains(w, "/") && len(words[i-1]) == 1 {
				fields[3] = words[i-1] + " " + w
			}
		case cloud.MatchString(w) && fields[4] == "-":
			fields[4] = w
		case temp.MatchString(w):
			fields[5] = w
		case pressure.MatchString(w):
			fields[6] = strings.TrimPrefix(w, "Q")
		}
	}
	return tableLine(fields)
}

func tableLine(f []string) string {
	return fmt.Sprintf("%-4s  %-5s  %-14s  %-9s  %-9s  %-7s  %s", f[0], f[1], f[2], f[3], f[4], f[5], f[6])
}

func display(out, diag io.Writer, ids []string, info map[string]string, rows []report, o options, now time.Time) error {
	stations := group(ids, rows, o)
	if o.json {
		if err := json.NewEncoder(out).Encode(stations); err != nil {
			return err
		}
	}
	if o.compact {
		header := tableLine([]string{"ICAO", "TIME", "WIND", "VIS", "CLOUDS", "T/TD", "QNH"})
		if o.age {
			header += "   AGE"
		}
		fmt.Fprintln(out, header)
	}
	missing := false
	for _, s := range stations {
		if !o.tafOnly && len(s.Reports) == 0 {
			fmt.Fprintf(diag, "%s: No METAR available\n", s.ID)
			missing = true
		}
		if !o.metarOnly && s.TAF == "" {
			fmt.Fprintf(diag, "%s: No TAF available\n", s.ID)
			missing = true
		}
		if o.json || len(s.Reports) == 0 && s.TAF == "" {
			continue
		}
		if !o.raw && !o.compact {
			fmt.Fprintln(out, paint(o.color, "1;36", s.ID)+strings.TrimPrefix(info[s.ID], s.ID))
		}
		for _, r := range s.Reports {
			switch {
			case o.raw:
				fmt.Fprintln(out, r.Raw)
			case o.compact:
				line := compactRow(r)
				if o.age && r.Time > 0 {
					line += fmt.Sprintf("   %dm", max(0, (now.Unix()-r.Time)/60))
				}
				fmt.Fprintln(out, line)
			default:
				fmt.Fprintln(out, observation(r, o, now))
			}
		}
		if s.TAF != "" {
			taf := s.TAF
			if !o.raw {
				taf = formatTAF(taf)
				if o.color {
					taf = tokens.ReplaceAllStringFunc(taf, func(w string) string { return paint(true, tokenColor(w, s.ID), w) })
				}
			}
			fmt.Fprintln(out, taf)
		}
	}
	if missing {
		return errors.New("incomplete weather data")
	}
	return nil
}
