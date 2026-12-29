package main

import (
	_ "embed"
	"flag"
	"fmt"
	"github.com/fuelflo/metar/v2/data"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

//go:embed VERSION
var version string

type options struct {
	etas                                                        []time.Time
	cacheDir                                                    string
	stream, explicitCount                                       bool
	progress                                                    bool
	n, timeout, wait                                            int
	raw, compact, json, metarOnly, tafOnly, age, verbose, color bool
	// printed is shared by batches and refreshes to separate airports.
	printed *bool
}

func main() { os.Exit(run()) }

func userAgent() string {
	return "metar/" + strings.TrimPrefix(strings.TrimSpace(version), "v") + " (+https://github.com/fuelflo/metar)"
}

func run() int {
	start := time.Now()
	var o options
	data.UserAgent = userAgent()
	noCache := flag.Bool("no-cache", false, "bypass weather cache")
	flag.IntVar(&o.n, "n", 4, "report count")
	flag.IntVar(&o.timeout, "t", 10, "timeout in seconds")
	flag.IntVar(&o.wait, "w", 0, "refresh interval in seconds")
	addETA := func(value string) error {
		times, err := parseETAs(value, start)
		if err == nil {
			o.etas = append(o.etas, times...)
		}
		return err
	}
	flag.Func("e", "UTC times to highlight in all TAFs", addETA)
	flag.Func("eta", "alias for -e", addETA)
	flag.BoolVar(&o.raw, "r", false, "raw")
	flag.BoolVar(&o.compact, "c", false, "compact")
	flag.BoolVar(&o.json, "j", false, "JSON")
	flag.BoolVar(&o.metarOnly, "m", false, "METAR only")
	flag.BoolVar(&o.tafOnly, "f", false, "TAF only")
	flag.BoolVar(&o.age, "a", false, "observation age")
	flag.BoolVar(&o.verbose, "v", false, "timing")
	flag.BoolVar(&o.stream, "stream", true, "stream multiple stations in two batches")
	noStream := flag.Bool("no-stream", false, "fetch all stations together in input order")
	noColor := flag.Bool("no-color", false, "disable color")
	update := flag.Bool("update-stations", false, "refresh user catalog")
	skip := flag.Bool("no-update", false, "disable automatic refresh")
	showVersion := flag.Bool("V", false, "version")
	search := flag.Bool("s", false, "airport search")
	countries := flag.Bool("lc", false, "countries")
	airports := flag.Bool("la", false, "airports by country")
	flag.Usage = func() { fmt.Fprint(os.Stderr, data.Help) }
	help := flag.Bool("h", false, "help")
	flag.BoolVar(help, "help", false, "help")
	flag.Parse()
	streamSet := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "n" {
			o.explicitCount = true
		}
		if f.Name == "stream" {
			streamSet = true
		}
	})
	if *help {
		fmt.Print(data.Help)
		return 0
	}
	if *showVersion {
		fmt.Println(strings.TrimSpace(version))
		return 0
	}
	args := flag.Args()
	if o.verbose {
		fmt.Fprintf(os.Stderr, "%s | %s | %s/%s\n", strings.TrimSpace(version), runtime.Version(), runtime.GOOS, runtime.GOARCH)
	}
	if *update {
		if flag.NFlag() != 1 || len(args) > 0 {
			return usageError("use --update-stations on its own")
		}
		if _, err := catalog(true, true); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	}
	if len(args) == 0 && !*countries {
		return usageError("missing station, search text or country code")
	}
	if streamSet && o.stream && (*noStream || o.json || *search || *countries || *airports) {
		return usageError("--stream requires text weather output")
	}
	o.stream = o.stream && !*noStream && !o.json && (!o.raw || streamSet)
	if len(o.etas) > 0 && (o.raw || o.json || o.compact || o.metarOnly || *search || *countries || *airports) {
		return usageError("-e requires normal TAF output or -f")
	}
	if o.n < 1 || o.n > 70 || o.timeout < 1 || o.timeout > 60 || o.wait != 0 && (o.wait < 60 || o.wait > 86400) {
		return usageError("expected -n 1..70, -t 1..60 and -w 60..86400 (0 runs once)")
	}
	if o.metarOnly && o.tafOnly || o.compact && (o.tafOnly || o.json || o.raw) || o.json && o.raw || o.age && (o.raw || o.json || o.tafOnly) {
		return usageError("incompatible output options")
	}
	c, err := catalog(!*skip && !*search && !*countries && !*airports, false)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if *search || *countries || *airports {
		if *search && (*countries || *airports) || *countries && *airports || o.raw || o.json || o.compact || o.age || o.wait != 0 || o.metarOnly || o.tafOnly {
			return usageError("use one lookup mode without weather options")
		}
		err := loadAirports(c).lookup(args, *search, *countries)
		if o.verbose {
			fmt.Fprintf(os.Stderr, "Total: %s\n", time.Since(start))
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	}
	db := loadAirports(c, args...)
	ids, unknown := db.resolve(args)
	for _, id := range unknown {
		fmt.Fprintf(os.Stderr, "%s: unknown station (try metar -s %s)\n", id, id)
	}
	if len(ids) == 0 {
		return 1
	}
	o.color = useColor(*noColor) && !o.raw && !o.json
	o.progress = !o.raw && !o.json && terminal(os.Stdout) && terminal(os.Stderr)
	if dir, err := os.UserCacheDir(); !*noCache && err == nil {
		o.cacheDir = filepath.Join(dir, "metar", "weather")
	}
	if o.compact {
		o.n = 1
		o.metarOnly = true
	}
	o.printed = new(bool)
	for {
		before := time.Now()
		err := printWeather(endpoint, ids, db.info, o, os.Stdout, os.Stderr)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		if o.verbose {
			fmt.Fprintf(os.Stderr, "Fetch and display: %s Total: %s\n", time.Since(before), time.Since(start))
		}
		if o.wait == 0 {
			if err != nil || len(unknown) > 0 {
				return 1
			}
			return 0
		}
		delay := refreshDelay(time.Duration(o.wait)*time.Second, err)
		if delay == 0 {
			return 1
		}
		if o.verbose {
			fmt.Fprintf(os.Stderr, "Next refresh in %s\n", delay)
		}
		time.Sleep(delay)
		start = time.Now()
	}
}

func usageError(msg string) int { fmt.Fprintln(os.Stderr, msg+"; see metar -h"); return 2 }
