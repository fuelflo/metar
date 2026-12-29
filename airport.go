package main

import (
	"fmt"
	"github.com/fuelflo/metar/v2/data"
	"sort"
	"strings"
)

type airports struct {
	info, iata, countries map[string]string
	lines                 []string
}

// With station arguments, only build headers for the requested airports.
func loadAirports(c data.Catalog, args ...string) airports {
	wanted := make(map[string]bool, len(args))
	for _, arg := range args {
		wanted[strings.ToUpper(arg)] = true
	}
	db := airports{map[string]string{}, map[string]string{}, map[string]string{}, c.Stations}
	for _, line := range c.Countries {
		p := strings.Split(line, ";")
		db.countries[p[0]] = fmt.Sprintf("%s %s (%s)", p[1], p[0], p[2])
	}
	for _, line := range db.lines {
		if len(wanted) > 0 {
			id, rest, _ := strings.Cut(line, ";")
			code, _, _ := strings.Cut(rest, ";")
			if !wanted[id] && !wanted[code] {
				continue
			}
		}
		p := strings.Split(line, ";")
		id, code := p[0], p[1]
		if code != "" {
			db.iata[code] = id
		} else {
			code = "---"
		}
		db.info[id] = fmt.Sprintf("%s (%s) %s, %s %s %s", id, code, p[2], db.countries[p[3]], p[4], p[5])
	}
	return db
}

func (db airports) resolve(args []string) (ids, unknown []string) {
	seen := map[string]bool{}
	for _, arg := range args {
		id := strings.ToUpper(arg)
		if db.info[id] == "" && db.iata[id] != "" {
			id = db.iata[id]
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		if db.info[id] == "" {
			unknown = append(unknown, id)
		} else {
			ids = append(ids, id)
		}
	}
	return
}

func (db airports) lookup(args []string, search, countries bool) error {
	if search || countries {
		query := strings.ToUpper(strings.Join(args, " "))
		source := db.info
		if countries {
			source = db.countries
		}
		var hits []string
		for _, line := range source {
			if strings.Contains(strings.ToUpper(line), query) {
				hits = append(hits, line)
			}
		}
		if len(hits) == 0 {
			return fmt.Errorf("no matches for %q", query)
		}
		sort.Strings(hits)
		fmt.Println(strings.Join(hits, "\n"))
		return nil
	}
	for _, arg := range args {
		code := strings.ToUpper(arg)
		if db.countries[code] == "" {
			return fmt.Errorf("unknown country code: %s", code)
		}
		var hits []string
		for _, line := range db.lines {
			p := strings.Split(line, ";")
			if p[3] == code {
				hits = append(hits, fmt.Sprintf("%s %-3s %s %s", p[0], p[1], code, p[2]))
			}
		}
		if len(hits) == 0 {
			return fmt.Errorf("%s: no airports found", code)
		}
		sort.Strings(hits)
		fmt.Printf("%s\n%s\n%d airports found\n", db.countries[code], strings.Join(hits, "\n"), len(hits))
	}
	return nil
}
