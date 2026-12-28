package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

const endpoint = "https://aviationweather.gov/api/data/metar"

type report struct {
	ID   string   `json:"icaoId"`
	Time int64    `json:"obsTime"`
	Temp *float64 `json:"temp"`
	Dew  *float64 `json:"dewp"`
	Wind *float64 `json:"wspd"`
	Raw  string   `json:"rawOb"`
	TAF  string   `json:"rawTaf,omitempty"`
}

func fetch(base string, ids []string, o options) ([]report, error) {
	q := url.Values{"ids": {strings.Join(ids, ",")}, "format": {"json"}}
	if o.tafOnly {
		base = strings.TrimSuffix(base, "/metar") + "/taf"
	} else {
		// Without hours the service returns only the latest observation.
		if o.n > 1 {
			q.Set("hours", strconv.Itoa(o.n+2))
		}
		if !o.metarOnly {
			q.Set("taf", "true")
		}
	}
	client := http.Client{Timeout: time.Duration(o.timeout) * time.Second}
	res, err := client.Get(base + "?" + q.Encode())
	if err != nil {
		return nil, weatherError(err, o.timeout)
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNoContent {
		return nil, nil
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("weather service: %s", res.Status)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, weatherError(err, o.timeout)
	}
	var rows []report
	if err = json.Unmarshal(body, &rows); err != nil {
		return nil, fmt.Errorf("weather JSON: %w", err)
	}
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
