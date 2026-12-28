package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Expired entries with validators can only be used after a successful 304.
type weatherEntry struct {
	Origin, Expires time.Time
	ETag            string
	Rows            []report
}

func lookupWeather(dir, url string) (string, weatherEntry) {
	if dir == "" {
		return "", weatherEntry{}
	}
	path := filepath.Join(dir, fmt.Sprintf("%x.json", sha256.Sum256([]byte(url))))
	var entry weatherEntry
	b, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(b, &entry) != nil || len(entry.Rows) == 0 || entry.Origin.After(time.Now()) || entry.Expires.Sub(entry.Origin) > time.Minute || time.Since(entry.Origin) > 24*time.Hour {
		return path, weatherEntry{}
	}
	return path, entry
}

// Only reuse explicitly fresh responses. Count upstream age and time in transit.
func freshness(h http.Header, started time.Time) (time.Time, time.Time, bool) {
	ttl := -1
	for _, directive := range strings.Split(strings.Join(h.Values("Cache-Control"), ","), ",") {
		key, v, _ := strings.Cut(strings.TrimSpace(directive), "=")
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "no-store", "no-cache":
			return time.Time{}, time.Time{}, false
		case "max-age":
			n, err := strconv.Atoi(strings.Trim(strings.TrimSpace(v), `"`))
			if err != nil || n <= 0 || ttl != -1 {
				return time.Time{}, time.Time{}, false
			}
			ttl = min(n, 60)
		}
	}
	if ttl < 0 || h.Get("Vary") != "" && !strings.EqualFold(h.Get("Vary"), "Accept-Encoding") {
		return time.Time{}, time.Time{}, false
	}
	origin := started
	if age := h.Get("Age"); age != "" {
		n, err := strconv.Atoi(age)
		if err != nil || n < 0 || n >= ttl {
			return time.Time{}, time.Time{}, false
		}
		origin = origin.Add(-time.Duration(n) * time.Second)
	}
	if date, err := http.ParseTime(h.Get("Date")); err == nil && date.Before(origin) {
		origin = date
	}
	expires := origin.Add(time.Duration(ttl) * time.Second)
	return origin, expires, expires.After(time.Now())
}

func removeWeather(path string) {
	if path != "" {
		_ = os.Remove(path)
	}
}

func storeWeather(path string, h http.Header, started time.Time, rows []report) {
	if path == "" {
		return
	}
	origin, expires, ok := freshness(h, started)
	if !ok || len(rows) == 0 {
		removeWeather(path)
		return
	}
	dir := filepath.Dir(path)
	if os.MkdirAll(dir, 0700) != nil {
		return
	}
	// Keep validators for at most one day; prune on subsequent writes.
	files, _ := os.ReadDir(dir)
	for _, f := range files {
		if !strings.HasSuffix(f.Name(), ".json") {
			continue
		}
		if info, err := f.Info(); err == nil && time.Since(info.ModTime()) > 24*time.Hour {
			removeWeather(filepath.Join(dir, f.Name()))
		}
	}
	tmp, err := os.CreateTemp(dir, ".weather-*")
	if err != nil {
		return
	}
	defer os.Remove(tmp.Name())
	err = json.NewEncoder(tmp).Encode(weatherEntry{origin, expires, h.Get("ETag"), rows})
	if closeErr := tmp.Close(); err == nil && closeErr == nil {
		_ = os.Rename(tmp.Name(), path)
	}
}
