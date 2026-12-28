package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestWeatherCache(t *testing.T) {
	var calls atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.UserAgent() != userAgent() || r.Header.Get("Accept") != "application/json" || r.URL.Query().Get("ids") != "EDDM,EGLL" {
			t.Error(r.Header, r.URL)
		}
		w.Header().Set("Cache-Control", "max-age=60")
		w.Header().Set("ETag", `"v1"`)
		switch calls.Add(1) {
		case 2:
			if r.Header.Get("If-None-Match") != `"v1"` {
				t.Error("missing conditional request")
			}
			w.WriteHeader(304)
			return
		case 3:
			if r.Header.Get("If-None-Match") != "" || r.Header.Get("Cache-Control") != "no-cache" {
				t.Error("cache not bypassed")
			}
		case 4:
			w.WriteHeader(502)
			return
		}
		fmt.Fprint(w, `[{"icaoId":"EDDM","rawOb":"EDDM"},{"icaoId":"EGLL","rawOb":"EGLL"}]`)
	}))
	defer s.Close()
	o := options{cacheDir: t.TempDir(), timeout: 2, metarOnly: true, n: 1, raw: true, verbose: true}
	var out, diag bytes.Buffer
	run := func(a, b string, opts options) error {
		out.Reset()
		diag.Reset()
		return printWeather(s.URL, []string{a, b}, nil, opts, &out, &diag)
	}
	if err := run("EGLL", "EDDM", o); err != nil || out.String() != "EGLL\nEDDM\n" || !strings.Contains(diag.String(), "Wait for first byte") {
		t.Fatal(err, out.String(), diag.String())
	}
	if err := run("EDDM", "EGLL", o); err != nil || out.String() != "EDDM\nEGLL\n" || calls.Load() != 1 || !strings.Contains(diag.String(), "Local cache") {
		t.Fatal(err, out.String(), diag.String())
	}
	expire := func() {
		path, e := lookupWeather(o.cacheDir, s.URL+"?format=json&ids=EDDM%2CEGLL")
		if len(e.Rows) != 2 {
			t.Fatal("missing entry")
		}
		e.Origin = time.Now().Add(-2 * time.Minute)
		e.Expires = e.Origin.Add(time.Minute)
		b, _ := json.Marshal(e)
		if err := os.WriteFile(path, b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	expire()
	if err := run("EDDM", "EGLL", o); err != nil || calls.Load() != 2 || !strings.Contains(diag.String(), "304") || out.Len() == 0 {
		t.Fatal(err, diag.String())
	}
	bypass := o
	bypass.cacheDir = ""
	if err := run("EDDM", "EGLL", bypass); err != nil || calls.Load() != 3 {
		t.Fatal(err)
	}
	expire()
	if err := run("EDDM", "EGLL", o); err == nil || out.Len() != 0 {
		t.Fatal("stale response served")
	}
}

func TestFreshness(t *testing.T) {
	now := time.Now()
	h := http.Header{}
	for _, control := range []string{"", "max-age=0", "max-age=60, no-store", "no-cache, max-age=60", "max-age=10,max-age=8"} {
		h.Set("Cache-Control", control)
		if _, _, ok := freshness(h, now); ok {
			t.Error(control)
		}
	}
	h.Set("Cache-Control", "public, max-age=300")
	h.Set("Age", "20")
	if _, expires, ok := freshness(h, now); !ok || !expires.Equal(now.Add(40*time.Second)) {
		t.Error(expires)
	}
	h.Set("Date", now.Add(-70*time.Second).UTC().Format(http.TimeFormat))
	if _, _, ok := freshness(h, now); ok {
		t.Fatal("old response accepted")
	}
}

func TestRateLimit(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	if retryAfter(now.Add(90*time.Second).Format(http.TimeFormat), now) != 90*time.Second {
		t.Fatal("HTTP date")
	}
	limited := responseError(&http.Response{StatusCode: 429, Header: http.Header{"Retry-After": {"125"}}})
	if refreshDelay(time.Minute, errors.Join(errors.New("other"), fmt.Errorf("group: %w", limited))) != 125*time.Second {
		t.Fatal(limited)
	}
	blocked := responseError(&http.Response{StatusCode: 403})
	if refreshDelay(time.Minute, errors.Join(blocked, limited)) != 0 {
		t.Fatal("watch would retry forbidden request")
	}
	var calls atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1); w.WriteHeader(429) }))
	defer s.Close()
	var buf bytes.Buffer
	err := printWeather(s.URL, []string{"EDDM", "EGLL"}, nil, options{stream: true, timeout: 2}, &buf, &buf)
	if err == nil || calls.Load() != 1 || !strings.Contains(err.Error(), "rate limit") {
		t.Fatal(err, calls.Load())
	}
}
