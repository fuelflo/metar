package main

import (
	_ "embed"
	"flag"
	"fmt"
	"metar/data"
	"os"
	"runtime"
	"strings"
	"time"
)

//go:embed VERSION
var version string

type options struct {
	n, timeout, wait                                            int
	raw, compact, json, metarOnly, tafOnly, age, verbose, color bool
}

func main() { os.Exit(run()) }

func run() int {
	start := time.Now()
	var o options
	flag.IntVar(&o.n, "n", 4, "report count")
	flag.IntVar(&o.timeout, "t", 10, "timeout in seconds")
	flag.IntVar(&o.wait, "w", 0, "refresh interval in seconds")
	flag.BoolVar(&o.raw, "r", false, "raw")
	flag.BoolVar(&o.compact, "c", false, "compact")
	flag.BoolVar(&o.json, "j", false, "JSON")
	flag.BoolVar(&o.metarOnly, "m", false, "METAR only")
	flag.BoolVar(&o.tafOnly, "f", false, "TAF only")
	flag.BoolVar(&o.age, "a", false, "observation age")
	flag.BoolVar(&o.verbose, "v", false, "timing")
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
	if o.n < 1 || o.n > 70 || o.timeout < 1 || o.timeout > 60 || o.wait < 0 || o.wait > 86400 {
		return usageError("expected -n 1..70, -t 1..60 and -w 0..86400")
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
	if o.compact {
		o.n = 1
		o.metarOnly = true
	}
	for {
		before := time.Now()
		reports, err := fetch(endpoint, ids, o)
		elapsed := time.Since(before)
		if err == nil {
			err = display(os.Stdout, os.Stderr, ids, db.info, reports, o, time.Now())
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		if o.verbose {
			fmt.Fprintf(os.Stderr, "Download: %s Total: %s\n", elapsed, time.Since(start))
		}
		if o.wait == 0 {
			if err != nil || len(unknown) > 0 {
				return 1
			}
			return 0
		}
		time.Sleep(time.Duration(o.wait) * time.Second)
		start = time.Now()
	}
}

func usageError(msg string) int { fmt.Fprintln(os.Stderr, msg+"; see metar -h"); return 2 }
