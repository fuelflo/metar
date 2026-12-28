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

// Keep the normal request batched. Streaming trades input order for earlier
// output, with a fixed two-request limit regardless of the number of stations.
func printWeather(base string, ids []string, info map[string]string, o options, out, diag io.Writer) error {
	if !o.stream || len(ids) < 2 {
		rows, err := requestWeather(base, ids, o, diag)
		if err != nil {
			return err
		}
		return display(out, diag, ids, info, rows, o, time.Now())
	}
	type batch struct {
		ids  []string
		rows []report
		err  error
		log  string
	}
	results := make(chan batch, 2)
	mid := len(ids) / 2
	start := func(part []string) {
		go func() {
			var log strings.Builder
			rows, err := requestWeather(base, part, o, &log)
			results <- batch{part, rows, err, log.String()}
		}()
	}
	start(ids[:mid])
	// Space request starts by one second. An early rejection cancels the second.
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	next := timer.C
	var failures []error
	header := true
	for received := 0; received < 2; {
		var b batch
		select {
		case <-next:
			start(ids[mid:])
			next = nil
			continue
		case b = <-results:
			received++
		}
		if b.log != "" {
			fmt.Fprint(diag, b.log)
		}
		if b.err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", strings.Join(b.ids, ", "), b.err))
			var service *serviceError
			if next != nil && errors.As(b.err, &service) && (service.stop || service.delay > 0) {
				break
			}
			continue
		}
		err := displayBatch(out, diag, b.ids, info, b.rows, o, time.Now(), header)
		header = false
		if err != nil {
			failures = append(failures, err)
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
