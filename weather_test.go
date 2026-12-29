package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/fuelflo/metar/v2/data"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

func fetch(base string, ids []string, o options) ([]report, error) {
	return requestWeather(base, ids, o, io.Discard)
}

func TestWeather(t *testing.T) {
	fixture, err := os.ReadFile("testdata/metar.json")
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("ids") != "EDDM,EGLL" || q.Get("hours") != "12" || q.Get("taf") != "true" || q.Get("format") != "json" {
			t.Errorf("bad query: %s", r.URL)
		}
		w.Write(fixture)
	}))
	defer server.Close()
	c, err := data.Load("")
	if err != nil {
		t.Fatal(err)
	}
	db := loadAirports(c)
	ids, bad := db.resolve([]string{"muc", "EDDM", "lhr", "MUC", "unknown"})
	if !slices.Equal(ids, []string{"EDDM", "EGLL"}) || !slices.Equal(bad, []string{"UNKNOWN"}) {
		t.Fatal(ids, bad)
	}
	rows, err := fetch(server.URL, ids, options{timeout: 2, n: 10, explicitCount: true})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1798466520, 0)
	var out, diag bytes.Buffer
	show := func(o options) error {
		out.Reset()
		diag.Reset()
		return display(&out, &diag, ids, db.info, rows, o, now)
	}
	if err := show(options{n: 1, age: true}); err == nil || !strings.Contains(diag.String(), "EGLL: No TAF") || !strings.Contains(out.String(), "[WC 4°C | RH 87%] [12 min]") || strings.Contains(out.String(), "older") {
		t.Fatal(out.String(), diag.String())
	}
	if err := show(options{n: 1, metarOnly: true, compact: true}); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 || strings.Join(strings.Fields(lines[1]), " ") != "EDDM 1350Z 26018G28KT 9999 SCT016 08/06 1017" || !strings.Contains(lines[2], "CAVOK") {
		t.Fatal(lines)
	}
	if err := show(options{n: 1, metarOnly: true, raw: true}); err != nil || out.String() != rows[1].Raw+"\n"+rows[0].Raw+"\n" {
		t.Fatal(out.String(), err)
	}
	if err := show(options{n: 1, metarOnly: true, json: true}); err != nil || !json.Valid(out.Bytes()) || !strings.Contains(out.String(), `"temp":0,"dewp":null`) || strings.Contains(out.String(), "rawTaf") {
		t.Fatal(out.String(), err)
	}
}

func TestHistoryWindow(t *testing.T) {
	for _, tc := range []struct {
		count    int
		explicit bool
		want     string
	}{
		{4, false, "4"}, {4, true, "6"}, {1, true, ""},
		{34, true, "36"}, {35, true, "36"}, {70, true, "36"},
	} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if got := r.URL.Query().Get("hours"); got != tc.want {
				t.Errorf("n=%d explicit=%t: hours=%q, want %q", tc.count, tc.explicit, got, tc.want)
			}
			w.WriteHeader(http.StatusNoContent)
		}))
		_, err := fetch(s.URL, []string{"EDDM"}, options{n: tc.count, explicitCount: tc.explicit, timeout: 2})
		s.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestLatestQueries(t *testing.T) {
	for _, tc := range []struct {
		o         options
		path, taf string
	}{
		{options{n: 1}, "/metar", "true"},
		{options{n: 1, metarOnly: true}, "/metar", ""},
		{options{n: 4, tafOnly: true}, "/taf", ""},
	} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if r.URL.Path != tc.path || q.Has("hours") || q.Get("taf") != tc.taf || q.Get("ids") != "KJFK" {
				t.Error(r.URL)
			}
			fmt.Fprint(w, `[{"icaoId":"KJFK","rawTAF":"TAF KJFK"}]`)
		}))
		rows, err := fetch(s.URL+"/metar", []string{"KJFK"}, tc.o)
		s.Close()
		if err != nil || len(rows) != 1 || rows[0].TAF != "TAF KJFK" {
			t.Fatal(rows, err)
		}
	}
}

func TestSelectedAirports(t *testing.T) {
	c, err := data.Load("")
	if err != nil {
		t.Fatal(err)
	}
	args := []string{"del", "PVG", "bggh", "VIDP", "invalid"}
	db := loadAirports(c, args...)
	ids, bad := db.resolve(args)
	if len(db.info) != 3 || !slices.Equal(ids, []string{"VIDP", "ZSPD", "BGGH"}) || !slices.Equal(bad, []string{"INVALID"}) {
		t.Fatal(ids, bad)
	}
}

func TestStreamingOrderAndProgress(t *testing.T) {
	second := make(chan struct{})
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("ids")
		if id == "EDDM" {
			select {
			case <-second:
			case <-r.Context().Done():
				return
			}
			time.Sleep(50 * time.Millisecond)
		} else {
			close(second)
		}
		json.NewEncoder(w).Encode([]report{{ID: id, Raw: id + " 281200Z CAVOK"}})
	}))
	defer s.Close()
	var out, diag bytes.Buffer
	o := options{stream: true, progress: true, compact: true, metarOnly: true, n: 1, timeout: 3}
	err := printWeather(s.URL, []string{"EDDM", "EGLL"}, nil, o, &out, &diag)
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if err != nil || len(lines) != 3 || !strings.HasPrefix(lines[1], "EDDM") || !strings.HasPrefix(lines[2], "EGLL") {
		t.Fatal(err, out.String())
	}
	if !strings.Contains(diag.String(), "Waiting for weather: EDDM, EGLL...") || !strings.HasSuffix(diag.String(), "\r\x1b[2K") {
		t.Fatalf("progress: %q", diag.String())
	}
}

func TestStreamingFirstOutput(t *testing.T) {
	for _, fail := range []bool{false, true} {
		release := make(chan struct{})
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ids := r.URL.Query().Get("ids")
			switch ids {
			case "VIDP":
				select {
				case <-release:
				case <-r.Context().Done():
					return
				}
				if fail {
					w.WriteHeader(503)
					return
				}
			case "BGGH,ZSPD":
			default:
				t.Errorf("unexpected batch %s", ids)
			}
			var rows []report
			for _, id := range strings.Split(ids, ",") {
				rows = append(rows, report{ID: id, Raw: id + " 281200Z CAVOK"})
			}
			json.NewEncoder(w).Encode(rows)
		}))
		r, w := io.Pipe()
		done := make(chan error, 1)
		go func() {
			done <- printWeather(s.URL, []string{"VIDP", "ZSPD", "BGGH"}, nil, options{stream: true, compact: true, metarOnly: true, n: 1, timeout: 3}, w, io.Discard)
			w.Close()
		}()
		reader := bufio.NewReader(r)
		header, _ := reader.ReadString('\n')
		first, _ := reader.ReadString('\n')
		close(release)
		rest, _ := io.ReadAll(reader)
		err := <-done
		s.Close()
		if !strings.HasPrefix(header, "ICAO") || !strings.HasPrefix(first, "ZSPD") || !strings.HasPrefix(string(rest), "BGGH") || strings.Contains(string(rest), "ICAO") {
			t.Fatal(header, first, string(rest))
		}
		if fail {
			if err == nil || !strings.Contains(err.Error(), "VIDP: weather service: 503") {
				t.Fatal(err)
			}
		} else if err != nil || !strings.Contains(string(rest), "VIDP") {
			t.Fatal(err, string(rest))
		}
	}
}

func TestAirportSeparator(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var rows []report
		for _, id := range strings.Split(r.URL.Query().Get("ids"), ",") {
			if id != "BGGH" {
				rows = append(rows, report{ID: id, Raw: id + " 281200Z CAVOK"})
			}
		}
		json.NewEncoder(w).Encode(rows)
	}))
	defer s.Close()
	const separated = "EDDM\nEDDM 281200Z CAVOK\n\nEGLL\nEGLL 281200Z CAVOK\n"
	for _, tc := range []struct {
		name string
		ids  []string
		o    options
		want string
	}{
		{"single batch", []string{"EDDM", "EGLL"}, options{}, separated},
		{"two batches", []string{"EDDM", "EGLL"}, options{stream: true}, separated},
		{"first batch empty", []string{"BGGH", "EDDM"}, options{stream: true}, "EDDM\nEDDM 281200Z CAVOK\n"},
		{"station without data", []string{"EDDM", "BGGH", "EGLL"}, options{}, separated},
		{"raw", []string{"EDDM", "EGLL"}, options{stream: true, raw: true}, "EDDM 281200Z CAVOK\nEGLL 281200Z CAVOK\n"},
	} {
		tc.o.metarOnly, tc.o.n, tc.o.timeout = true, 1, 3
		var out bytes.Buffer
		// Stations without data make printWeather return an error; only the layout matters here.
		printWeather(s.URL, tc.ids, nil, tc.o, &out, io.Discard)
		got := out.String()
		if !tc.o.raw {
			got = strings.ReplaceAll(got, factors(report{}), "")
		}
		if got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestRefreshSeparator(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode([]report{{ID: "EDDM", Raw: "EDDM 281200Z CAVOK"}})
	}))
	defer s.Close()
	var out bytes.Buffer
	o := options{metarOnly: true, n: 1, timeout: 3, printed: new(bool)}
	for range 2 {
		if err := printWeather(s.URL, []string{"EDDM"}, nil, o, &out, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	block := "EDDM\nEDDM 281200Z CAVOK" + factors(report{}) + "\n"
	if out.String() != block+"\n"+block {
		t.Fatalf("got %q", out.String())
	}
}

func TestWeatherTimeout(t *testing.T) {
	err := &url.Error{Op: "Get", URL: endpoint, Err: context.DeadlineExceeded}
	for seconds, hint := range map[int]string{10: "-t 20", 45: "-t 60", 60: "try again later"} {
		msg := weatherError(err, seconds).Error()
		if !strings.Contains(msg, hint) || strings.Contains(msg, endpoint) {
			t.Error(msg)
		}
	}
	if weatherError(context.Canceled, 10) != context.Canceled {
		t.Fatal("unexpected rewrite of a non-timeout error")
	}
}

func TestHTTPFailures(t *testing.T) {
	for _, status := range []int{204, 429, 500, 200} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(status); fmt.Fprint(w, "invalid") }))
		rows, err := fetch(s.URL, []string{"EDDM"}, options{timeout: 2, n: 1})
		s.Close()
		if len(rows) != 0 || (err == nil) != (status == 204) {
			t.Errorf("status %d: %v", status, err)
		}
	}
}

func TestFormatting(t *testing.T) {
	raw := "TAF EDDM CAVOK PROB30 TEMPO RA BECMG BR FM290800 CAVOK"
	var buf bytes.Buffer
	for _, rawMode := range []bool{false, true} {
		buf.Reset()
		err := display(&buf, &buf, []string{"EDDM"}, nil, []report{{ID: "EDDM", TAF: raw}}, options{tafOnly: true, color: true, raw: rawMode}, time.Time{})
		if err != nil || rawMode && buf.String() != raw+"\n" || !rawMode && (!strings.Contains(buf.String(), "\033[1;35mTEMPO") || !strings.Contains(buf.String(), "\033[32mCAVOK")) {
			t.Fatal(buf.String(), err)
		}
	}
	if got := formatTAF(raw); got != "TAF EDDM CAVOK\n    PROB30 TEMPO RA\n    BECMG BR\n    FM290800 CAVOK" {
		t.Error(got)
	}
	r := report{ID: "EDDM", Raw: "EDDM  281200Z 26008KT 0800 +TSRA M01/M02 Q1012"}
	if got := observation(r, options{}, time.Time{}); got != r.Raw {
		t.Error(got)
	}
	if got := observation(r, options{color: true}, time.Time{}); !strings.Contains(got, "\x1b[31m+TSRA") || !strings.Contains(got, "\x1b[1;36mEDDM") {
		t.Error(got)
	}
	t.Setenv("NO_COLOR", "")
	if useColor(false) {
		t.Fatal("NO_COLOR ignored")
	}
}
