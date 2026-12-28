package data

import (
	"compress/gzip"
	_ "embed"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

//go:embed stations.json
var embedded []byte

type Catalog struct {
	Updated   time.Time
	Countries []string
	Stations  []string
}

var idPattern = regexp.MustCompile(`^[A-Z0-9-]{3,12}$`)
var countryPattern = regexp.MustCompile(`^[A-Z]{2}$`)
var aliasPattern = regexp.MustCompile(`^[A-Z]{3}$`)

func clean(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == ';' {
			return ' '
		}
		return r
	}, s))
}

func (c Catalog) Validate() error {
	if c.Updated.IsZero() || len(c.Countries) < 200 || len(c.Stations) < 7000 {
		return fmt.Errorf("incomplete or invalid station catalog")
	}
	countries, ids, aliases := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, line := range c.Countries {
		p := strings.Split(line, ";")
		if len(p) != 3 || !countryPattern.MatchString(p[0]) || countries[p[0]] || p[1] == "" || clean(p[1]) != p[1] || !countryPattern.MatchString(p[2]) {
			return fmt.Errorf("invalid country %q", line)
		}
		countries[p[0]] = true
	}
	for _, line := range c.Stations {
		p := strings.Split(line, ";")
		if len(p) != 6 || !idPattern.MatchString(p[0]) || ids[p[0]] || p[1] != "" && !aliasPattern.MatchString(p[1]) || p[2] == "" || clean(p[2]) != p[2] || !countries[p[3]] {
			return fmt.Errorf("invalid station %q", line)
		}
		ids[p[0]] = true
		if p[1] != "" && aliases[p[1]] {
			return fmt.Errorf("duplicate IATA code %s", p[1])
		}
		aliases[p[1]] = true
		for i, limit := range []float64{90, 180} {
			v, err := strconv.ParseFloat(p[i+4], 64)
			if err != nil || math.IsNaN(v) || math.Abs(v) > limit {
				return fmt.Errorf("invalid coordinates for %s", p[0])
			}
		}
	}
	return nil
}

func decode(b []byte) (Catalog, error) {
	var c Catalog
	if err := json.Unmarshal(b, &c); err != nil {
		return c, err
	}
	return c, c.Validate()
}

func Load(path string) (Catalog, error) {
	// The bundled snapshot is validated by TestCatalog before release.
	// Always validate user-writable snapshots at runtime.
	var base Catalog
	err := json.Unmarshal(embedded, &base)
	if err != nil {
		return base, err
	}
	if path != "" {
		if b, e := os.ReadFile(path); e == nil {
			if cached, e := decode(b); e == nil && cached.Updated.After(base.Updated) {
				return cached, nil
			}
		}
	}
	return base, nil
}

func Save(path string, c Catalog) error {
	if err := c.Validate(); err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".stations-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	enc.SetIndent("", " ")
	err = enc.Encode(c)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

const source = "https://davidmegginson.github.io/ourairports-data/"
const weatherSource = "https://aviationweather.gov/data/cache/stations.cache.json.gz"

// The CLI includes its embedded version. The standalone updater uses this default.
var UserAgent = "metar-stations (+https://github.com/fuelflo/metar)"

func download(url string, read func(io.Reader) error) error {
	client := http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", UserAgent)
	if url == weatherSource {
		req.Header.Set("Accept", "application/gzip, application/octet-stream, */*;q=0.1")
	} else {
		req.Header.Set("Accept", "text/csv, text/plain, */*;q=0.1")
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("%s: %s", url, resp.Status)
	}
	return read(resp.Body)
}

func readCSV(r io.Reader, columns string, visit func(map[string]string)) error {
	reader := csv.NewReader(r)
	names, err := reader.Read()
	if err != nil {
		return err
	}
	keys := strings.Fields(columns)
	indexes := map[string]int{}
	for _, k := range keys {
		i := slices.Index(names, k)
		if i < 0 {
			return fmt.Errorf("missing column %s", k)
		}
		indexes[k] = i
	}
	row := map[string]string{}
	for {
		values, err := reader.Read()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		for k, i := range indexes {
			row[k] = values[i]
		}
		visit(row)
	}
}

type weatherStation struct {
	ID            string `json:"id"`
	ICAO          string `json:"icaoId"`
	IATA          string `json:"iataId"`
	Site, Country string
	Lat, Lon      float64
	SiteType      []string
}

func Download() (Catalog, error) {
	c := Catalog{Updated: time.Now().UTC().Truncate(time.Second)}
	countries := map[string]bool{}
	err := download(source+"countries.csv", func(r io.Reader) error {
		return readCSV(r, "code name continent", func(p map[string]string) {
			code := p["code"]
			countries[code] = true
			c.Countries = append(c.Countries, code+";"+clean(p["name"])+";"+p["continent"])
		})
	})
	if err != nil {
		return c, err
	}
	stations := map[string]string{}
	aliases := map[string]bool{}
	err = download(source+"airports.csv", func(r io.Reader) error {
		return readCSV(r, "ident icao_code iata_code type name municipality iso_country latitude_deg longitude_deg", func(p map[string]string) {
			if p["type"] != "medium_airport" && p["type"] != "large_airport" {
				return
			}
			id := p["icao_code"]
			if id == "" {
				id = p["ident"]
			}
			name := clean(p["name"])
			if city := clean(p["municipality"]); city != "" {
				name += " (" + city + ")"
			}
			aliases[p["iata_code"]] = true
			stations[id] = strings.Join([]string{id, p["iata_code"], name, p["iso_country"], p["latitude_deg"], p["longitude_deg"]}, ";")
		})
	})
	if err != nil {
		return c, err
	}
	if len(stations) < 4500 {
		return c, fmt.Errorf("incomplete airport download")
	}
	var weather []weatherStation
	err = download(weatherSource, func(r io.Reader) error {
		gz, err := gzip.NewReader(r)
		if err != nil {
			return err
		}
		defer gz.Close()
		b, err := io.ReadAll(io.LimitReader(gz, 32<<20))
		if err != nil {
			return err
		}
		return json.Unmarshal(b, &weather)
	})
	if err != nil {
		return c, err
	}
	for _, s := range weather {
		if !slices.Contains(s.SiteType, "METAR") {
			continue
		}
		id := s.ICAO
		if id == "" {
			id = s.ID
		}
		if stations[id] != "" || !countries[s.Country] || !idPattern.MatchString(id) || math.Abs(s.Lat) > 90 || math.Abs(s.Lon) > 180 || s.Site == "" {
			continue
		}
		if aliases[s.IATA] {
			s.IATA = ""
		}
		aliases[s.IATA] = true
		stations[id] = fmt.Sprintf("%s;%s;%s;%s;%.5f;%.5f", id, s.IATA, clean(s.Site), s.Country, s.Lat, s.Lon)
	}
	for _, line := range stations {
		c.Stations = append(c.Stations, line)
	}
	sort.Strings(c.Stations)
	sort.Strings(c.Countries)
	return c, c.Validate()
}
