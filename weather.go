package main

import (
	"encoding/json"
	"fmt"
	"io"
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
	// Allow for hourly stations and a late observation.
	hours := o.n + 2
	q := url.Values{"ids": {strings.Join(ids, ",")}, "format": {"json"}, "hours": {strconv.Itoa(hours)}}
	if !o.metarOnly {
		q.Set("taf", "true")
	}
	client := http.Client{Timeout: time.Duration(o.timeout) * time.Second}
	res, err := client.Get(base + "?" + q.Encode())
	if err != nil {
		return nil, err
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
		return nil, err
	}
	var rows []report
	if err = json.Unmarshal(body, &rows); err != nil {
		return nil, fmt.Errorf("weather JSON: %w", err)
	}
	return rows, nil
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
