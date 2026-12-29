package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

const endpoint = "https://aviationweather.gov/api/data/metar"

const (
	requestSpacing = 650 * time.Millisecond
	orderGrace     = 300 * time.Millisecond
	waitNotice     = 250 * time.Millisecond
)

// Only the coordinator writes to the terminal, including verbose diagnostics.
func printWeather(base string, ids []string, info map[string]string, o options, out, diag io.Writer) error {
	if o.printed == nil {
		o.printed = new(bool)
	}
	parts := [][]string{ids}
	if o.stream && len(ids) > 1 && !o.json {
		mid := len(ids) / 2
		parts = [][]string{ids[:mid], ids[mid:]}
	}
	type batch struct {
		network bool
		index   int
		rows    []report
		err     error
		log     string
	}
	results := make(chan batch, len(parts))
	// Cache lookups run immediately. Only a second network request waits.
	gate := make(chan struct{})
	cancel := make(chan struct{})
	defer close(cancel)
	for i, part := range parts {
		go func() {
			var log strings.Builder
			var network bool
			wait := func() bool { network = true; return true }
			if i == 1 {
				wait = func() bool {
					select {
					case <-gate:
						network = true
						return true
					case <-cancel:
						return false
					}
				}
			}
			rows, err := fetchBatch(base, part, o, &log, wait)
			results <- batch{network, i, rows, err, log.String()}
		}()
	}
	var next <-chan time.Time
	if len(parts) == 2 {
		next = time.After(requestSpacing)
	}
	notice := time.NewTimer(waitNotice)
	defer notice.Stop()
	var grace <-chan time.Time
	var held *batch
	var done [2]bool
	showing := false
	clear := func() {
		if showing {
			fmt.Fprint(diag, "\r\x1b[2K")
			showing = false
		}
	}
	defer clear()
	show := func() {
		var pending []string
		for i, part := range parts {
			if !done[i] {
				pending = append(pending, part...)
			}
		}
		if len(pending) > 0 {
			label := strings.Join(pending[:min(4, len(pending))], ", ")
			if len(pending) > 4 {
				label += fmt.Sprintf(" +%d", len(pending)-4)
			}
			fmt.Fprintf(diag, "\rWaiting for weather: %s...", label)
			showing = true
		}
	}
	var failures []error
	header := true
	emit := func(b batch) {
		part := parts[b.index]
		if b.log != "" {
			fmt.Fprint(diag, b.log)
		}
		if b.err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", strings.Join(part, ", "), b.err))
			return
		}
		err := displayBatch(out, diag, part, info, b.rows, o, time.Now(), header)
		header = false
		if err != nil {
			failures = append(failures, err)
		}
	}
	waiting := false
	for remaining := len(parts); remaining > 0; {
		select {
		case <-notice.C:
			waiting = o.progress
		case <-next:
			close(gate)
			next = nil
			continue
		case <-grace:
			clear()
			emit(*held)
			held = nil
			grace = nil
		case b := <-results:
			clear()
			done[b.index] = true
			remaining--
			if b.index == 1 && !done[0] && b.err == nil {
				held = &b
				grace = time.After(orderGrace)
			} else {
				emit(b)
				if held != nil {
					emit(*held)
					held = nil
					grace = nil
				}
			}
			var service *serviceError
			if b.index == 0 && next != nil && remaining > 0 {
				if errors.As(b.err, &service) && (service.stop || service.delay > 0) {
					return errors.Join(failures...)
				}
				// A cache hit needs no gap before the only network request.
				if !b.network {
					close(gate)
					next = nil
				}
			}
		}
		if waiting && remaining > 0 {
			show()
		}
	}
	return errors.Join(failures...)
}

type report struct {
	ID   string   `json:"icaoId"`
	Time int64    `json:"obsTime"`
	Temp *float64 `json:"temp"`
	Dew  *float64 `json:"dewp"`
	Wind *float64 `json:"wspd"`
	Raw  string   `json:"rawOb"`
	TAF  string   `json:"rawTaf,omitempty"`
}

func requestWeather(base string, ids []string, o options, diag io.Writer) ([]report, error) {
	return fetchBatch(base, ids, o, diag, nil)
}

func fetchBatch(base string, ids []string, o options, diag io.Writer, wait func() bool) ([]report, error) {
	ordered := slices.Clone(ids)
	sort.Strings(ordered)
	q := url.Values{"ids": {strings.Join(ordered, ",")}, "format": {"json"}}
	if o.tafOnly {
		base = strings.TrimSuffix(base, "/metar") + "/taf"
	} else {
		// Without hours the service returns only the latest observation.
		if o.n > 1 {
			hours := 4
			if o.explicitCount {
				hours = min(o.n+2, 36)
			}
			q.Set("hours", strconv.Itoa(hours))
		}
		if !o.metarOnly {
			q.Set("taf", "true")
		}
	}
	req, err := http.NewRequest(http.MethodGet, base+"?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent())
	req.Header.Set("Accept", "application/json")
	path, cached := lookupWeather(o.cacheDir, req.URL.String())
	if o.verbose {
		fmt.Fprintf(diag, "Stations: %s | ", strings.Join(ids, ", "))
	}
	if time.Now().Before(cached.Expires) {
		if o.verbose {
			fmt.Fprintf(diag, "Local cache (response age %s)\n", time.Since(cached.Origin).Round(time.Second))
		}
		return cached.Rows, nil
	}
	if wait != nil && !wait() {
		return nil, errors.New("request canceled")
	}
	if cached.ETag != "" {
		req.Header.Set("If-None-Match", cached.ETag)
	}
	if o.cacheDir == "" {
		req.Header.Set("Cache-Control", "no-cache")
	}
	client := http.Client{Timeout: time.Duration(o.timeout) * time.Second}
	if o.verbose {
		var finish func()
		req, finish = traceRequest(req, diag)
		defer finish()
	}
	started := time.Now()
	res, err := client.Do(req)
	if err != nil {
		return nil, weatherError(err, o.timeout)
	}
	defer res.Body.Close()
	if o.verbose {
		fmt.Fprintf(diag, "%s | %s %s\n", req.URL.Host, res.Proto, res.Status)
	}
	if res.StatusCode == http.StatusNotModified && cached.ETag != "" {
		if tag := res.Header.Get("ETag"); tag != "" && strings.TrimPrefix(tag, "W/") != strings.TrimPrefix(cached.ETag, "W/") {
			removeWeather(path)
			return nil, fmt.Errorf("weather service returned a mismatched ETag")
		}
		if res.Header.Get("ETag") == "" {
			res.Header.Set("ETag", cached.ETag)
		}
		storeWeather(path, res.Header, started, cached.Rows)
		return cached.Rows, nil
	}
	if res.StatusCode == http.StatusNoContent {
		removeWeather(path)
		return nil, nil
	}
	if res.StatusCode != http.StatusOK {
		return nil, responseError(res)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, weatherError(err, o.timeout)
	}
	var rows []report
	if err = json.Unmarshal(body, &rows); err != nil {
		return nil, fmt.Errorf("weather JSON: %w", err)
	}
	storeWeather(path, res.Header, started, rows)
	return rows, nil
}

func weatherError(err error, seconds int) error {
	var networkErr net.Error
	if !errors.As(err, &networkErr) || !networkErr.Timeout() {
		return err
	}
	if seconds >= 60 {
		return fmt.Errorf("weather request timed out (limit %ds); try again later", seconds)
	}
	return fmt.Errorf("weather request timed out (limit %ds); try -t %d before the station codes", seconds, min(60, seconds*2))
}

type station struct {
	ID      string   `json:"icaoId"`
	Reports []report `json:"metars,omitempty"`
	TAF     string   `json:"rawTaf,omitempty"`
}

func group(ids []string, rows []report, o options) []station {
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Time > rows[j].Time })
	result := make([]station, len(ids))
	byID := map[string]*station{}
	for i, id := range ids {
		result[i].ID = id
		byID[id] = &result[i]
	}
	for _, r := range rows {
		s := byID[r.ID]
		if s == nil {
			continue
		}
		if !o.metarOnly && s.TAF == "" {
			s.TAF = r.TAF
		}
		if !o.tafOnly && r.Raw != "" && len(s.Reports) < o.n {
			r.TAF = ""
			s.Reports = append(s.Reports, r)
		}
	}
	return result
}
