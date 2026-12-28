package main

import (
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptrace"
	"strconv"
	"sync"
	"time"
)

type serviceError struct {
	message string
	delay   time.Duration
	stop    bool
}

func (e *serviceError) Error() string { return e.message }

func retryAfter(value string, now time.Time) time.Duration {
	if n, err := strconv.ParseUint(value, 10, 33); err == nil {
		return time.Duration(n) * time.Second
	}
	if date, err := http.ParseTime(value); err == nil {
		return max(0, date.Sub(now))
	}
	return 0
}

func responseError(res *http.Response) error {
	e := &serviceError{message: "weather service: " + res.Status}
	switch res.StatusCode {
	case 400:
		e.message += "; check station codes and query parameters"
		e.stop = true
	case 403:
		e.message += "; access restricted or blocked by a firewall"
		e.stop = true
	case 404:
		e.message += "; endpoint not found"
		e.stop = true
	case 429:
		e.message += "; rate limit reached"
		e.delay = time.Minute
	case 500, 502, 503, 504:
		e.message += "; temporary service failure"
	}
	e.delay = max(e.delay, retryAfter(res.Header.Get("Retry-After"), time.Now()))
	if e.delay > 0 {
		e.message += fmt.Sprintf("; wait at least %s before retrying", e.delay.Round(time.Millisecond))
	}
	return e
}

// A streaming run can have multiple failures. Respect the longest cooldown.
func refreshDelay(interval time.Duration, err error) time.Duration {
	if many, ok := err.(interface{ Unwrap() []error }); ok {
		for _, failure := range many.Unwrap() {
			interval = refreshDelay(interval, failure)
			if interval == 0 {
				return 0
			}
		}
		return interval
	}
	var service *serviceError
	if errors.As(err, &service) {
		if service.stop {
			return 0
		}
		return max(interval, service.delay)
	}
	return interval
}

// Dial callbacks may overlap (IPv4/IPv6) or complete after the request.
func traceRequest(req *http.Request, diag io.Writer) (*http.Request, func()) {
	var mu sync.Mutex
	marks := map[string]time.Time{}
	mark := func(k string) {
		mu.Lock()
		defer mu.Unlock()
		if marks[k].IsZero() {
			marks[k] = time.Now()
		}
	}
	trace := &httptrace.ClientTrace{
		DNSStart: func(httptrace.DNSStartInfo) { mark("dns") }, DNSDone: func(httptrace.DNSDoneInfo) { mark("resolved") },
		ConnectStart: func(string, string) { mark("connect") }, ConnectDone: func(_, _ string, err error) {
			if err == nil {
				mark("connected")
			}
		},
		TLSHandshakeStart: func() { mark("tls") }, TLSHandshakeDone: func(tls.ConnectionState, error) { mark("secure") },
		GotConn: func(info httptrace.GotConnInfo) {
			if info.Reused {
				mark("reused")
			}
		},
		WroteRequest: func(httptrace.WroteRequestInfo) { mark("sent") }, GotFirstResponseByte: func() { mark("first") },
	}
	return req.WithContext(httptrace.WithClientTrace(req.Context(), trace)), func() {
		mark("done")
		mu.Lock()
		defer mu.Unlock()
		if !marks["reused"].IsZero() {
			fmt.Fprint(diag, "Reused connection  ")
		}
		for _, p := range [][3]string{{"DNS", "dns", "resolved"}, {"Connect", "connect", "connected"}, {"TLS", "tls", "secure"}, {"Wait for first byte", "sent", "first"}, {"Download + processing", "first", "done"}} {
			a, b := marks[p[1]], marks[p[2]]
			if !a.IsZero() && !b.Before(a) {
				fmt.Fprintf(diag, "%s: %s  ", p[0], b.Sub(a).Round(time.Microsecond))
			}
		}
		fmt.Fprintln(diag)
	}
}
